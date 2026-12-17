package loop

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/BaaRai/airtex/internal/db"
	"github.com/BaaRai/airtex/internal/roles"
)

// errNoProgress is the round-acceptance contract violation (ARTEX
// PlanningNoProgressError learning): a round with open goals must dispatch,
// park, or complete — a no-op round is rejected and retried with backoff.
var errNoProgress = errors.New("planning round made no progress")

// plannerLoop is the brain's clock: three wake sources in one select
// (ARTEX §4.1) — edge signals, a heartbeat floor, and a recovery timer armed
// from the persisted planner backoff state.
func (e *Engine) plannerLoop(ctx context.Context, t *Task) {
	heartbeat := time.NewTicker(e.opts.Heartbeat)
	defer heartbeat.Stop()

	// Recovery timer from persisted planner_progress.next_check (survives
	// restarts; ARTEX §4.1 source 3).
	recovery := time.NewTimer(time.Hour)
	recovery.Stop()
	var recoveryC <-chan time.Time
	armRecovery := func() {
		recovery.Stop()
		recoveryC = nil
		ps, err := e.d.PlanningStateFor(ctx, t.id)
		if err != nil || ps.NextCheck == 0 {
			return
		}
		delay := time.Until(time.UnixMilli(ps.NextCheck))
		if delay < time.Second {
			delay = time.Second
		}
		recovery.Reset(delay)
		recoveryC = recovery.C
	}
	armRecovery()

	var lastRoundEnd time.Time

	for {
		select {
		case <-ctx.Done():
			return
		case <-t.notify:
			e.runRound(ctx, t, "edge", &lastRoundEnd, armRecovery)
		case tick := <-heartbeat.C:
			// Heartbeat deadlines are independent of edge traffic (ARTEX):
			// a tick that fired during a round is dropped, not queued.
			if !lastRoundEnd.IsZero() && tick.Before(lastRoundEnd) {
				break
			}
			e.runRound(ctx, t, "heartbeat", &lastRoundEnd, armRecovery)
		case <-recoveryC:
			e.runRound(ctx, t, "recovery", &lastRoundEnd, armRecovery)
		}
		armRecovery()
	}
}

// runRound is one planning round behind the guard sequence (ARTEX §4.3).
func (e *Engine) runRound(
	ctx context.Context,
	t *Task,
	src string,
	lastRoundEnd *time.Time,
	armRecovery func(),
) {
	// 1. Debounce: coalesce a burst of changes into one round.
	timer := time.NewTimer(e.opts.Debounce)
drain:
	for {
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-t.notify:
		case <-timer.C:
			break drain
		}
	}
	timer.Stop()

	// 2. Paused (user) — do not plan.
	row, err := e.taskRow(ctx, t.id)
	if err != nil {
		return
	}
	if row.Paused {
		return
	}

	// 3. Terminal — the run is over; a resume/nudge must not re-plan.
	if db.IsTerminal(row.Status) {
		return
	}

	// 4. Goalless branch: no open goals -> no planner. If the frontier is
	//    also drained, settle the task done (pure Go, zero LLM calls —
	//    ARTEX §4.3 gate 7).
	open, err := e.d.HasOpenGoal(ctx, t.id)
	if err == nil && !open {
		t.drainTriggers()
		if active, err := e.d.HasActiveWork(ctx, t.id); err == nil && !active {
			if won, err := e.d.SetTaskStatusGuarded(ctx, t.id, "done"); err == nil && won {
				log.Printf("[airtex] task %d: all goals met, frontier drained -> done", t.id)
				e.emitActivity(db.Activity{TaskID: t.id, Kind: "text",
					Summary: "task complete: all goals proven, frontier drained"})
			}
		}
		return
	}

	// 5. Budget gate: task tool-call budget exhausted -> forced wrap-up note
	//    instead of a normal dispatch round (ARTEX budgetStop learning).
	budgetNote := ""
	if row.MaxTurns > 0 {
		spent, err := e.d.CountToolUses(ctx, t.id)
		if err == nil && spent >= row.MaxTurns {
			budgetNote = fmt.Sprintf(
				"TASK BUDGET EXHAUSTED (%d/%d tool calls). Do NOT dispatch new work. "+
					"Prove or close what is verified; if nothing can be proven, stop dispatching.",
				spent, row.MaxTurns)
		}
	}

	// 6. Recovery backoff gate (durable; ARTEX §4.5).
	allowed, err := e.d.PlanningAllowed(ctx, t.id, time.Now())
	if err != nil || !allowed {
		armRecovery()
		return
	}

	// 7. The round itself.
	*lastRoundEnd = time.Now()
	e.planningRound(ctx, t, src, budgetNote, armRecovery)
}

func (e *Engine) planningRound(ctx context.Context, t *Task, src, budgetNote string, armRecovery func()) {
	provider, err := e.providerFor(ctx)
	if err != nil {
		log.Printf("[airtex] task %d: no LLM provider (%v) — idle until configured", t.id, err)
		return
	}
	if provider == nil {
		return // idle until an LLM is configured (ARTEX §3.4)
	}
	triggers := t.drainTriggers()
	overview, err := e.d.Overview(ctx, t.id)
	if err != nil {
		return
	}
	row, err := e.taskRow(ctx, t.id)
	if err != nil {
		return
	}

	round, err := (&roles.Planner{
		DB:          e.d,
		TaskID:      t.id,
		Provider:    provider,
		Playbook:    e.playbookOn(ctx),
		MaxTurns:    e.opts.PlannerMaxTurns,
		Workspace:   row.Repo,
		Attachments: e.attachments(ctx, t.id),
	}).Plan(ctx, roles.Situation{
		Goal:       row.Goal,
		Triggers:   renderTriggers(triggers),
		Overview:   overview,
		BudgetNote: budgetNote,
	})

	// Round-acceptance contract (ARTEX §4.5): dispatch, park, or complete.
	noProgress := err == nil && round != nil &&
		round.AddedWork == 0 && round.AddedGoals == 0 && !round.Waited &&
		round.GoalsProved == 0 && !round.CompleteCall && budgetNote == ""
	if noProgress {
		err = errNoProgress
	}

	if err != nil {
		if errors.Is(err, errNoProgress) {
			log.Printf("[airtex] task %d %s round: no progress — %v", t.id, src, err)
		} else {
			log.Printf("[airtex] task %d %s round failed: %v", t.id, src, err)
		}
		delay, rerr := e.d.RecordPlanningFailure(ctx, t.id, time.Now())
		if rerr == nil && delay > 0 {
			log.Printf("[airtex] task %d: planner backing off %s", t.id, delay)
		}
		armRecovery()
		return
	}

	if err := e.d.ClearPlanningFailure(ctx, t.id); err == nil {
		// success resets the ladder
	}

	// Completion: goal_met accepted, or the last goal just proved and the
	// frontier is clear -> settle done through the guarded CAS.
	complete := round != nil && round.CompleteCall
	if !complete && round != nil && round.GoalsProved > 0 {
		if open, err := e.d.HasOpenGoal(ctx, t.id); err == nil && !open {
			if active, err := e.d.HasActiveWork(ctx, t.id); err == nil && !active {
				complete = true
			}
		}
	}
	if complete {
		if won, err := e.d.SetTaskStatusGuarded(ctx, t.id, "done"); err == nil && won {
			log.Printf("[airtex] task %d: completed by planner round (%s)", t.id, src)
			e.emitActivity(db.Activity{TaskID: t.id, Kind: "text", Summary: "task complete"})
		}
	}
}

func renderTriggers(evs []TriggerEvent) []string {
	out := make([]string, 0, len(evs))
	for _, ev := range evs {
		out = append(out, ev.Text)
	}
	return out
}

func (e *Engine) emitActivity(a db.Activity) {
	if e.OnActivity != nil {
		e.OnActivity(a)
	}
	if a.TaskID != 0 {
		e.d.AddActivity(context.Background(), a)
	}
}
