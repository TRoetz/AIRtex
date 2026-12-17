package loop

import (
	"context"
	"errors"
	"log"
	"strconv"
	"time"

	"github.com/Autumn-27/norma/harness"

	"github.com/Autumn-27/norma/llm"
	"github.com/BaaRai/airtex/internal/db"
	"github.com/BaaRai/airtex/internal/roles"
)

// workerLoop is one pool slot (ARTEX §5.3): an ordered guard chain, then
// claim -> execute -> settle. Every sleep is a documented reason.
func (e *Engine) workerLoop(ctx context.Context, t *Task, name string) {
	for {
		select {
		case <-ctx.Done():
			return
		default:
		}
		// No LLM configured: idle without claiming (ARTEX §3.4 — a claimed
		// run with no provider would settle vacuously).
		provider, perr := e.providerFor(ctx)
		if perr != nil || provider == nil {
			if sleepCtx(ctx, 1500*time.Millisecond) {
				return
			}
			continue
		}
		row, err := e.taskRow(ctx, t.id)
		if err != nil {
			return
		}
		switch {
		case row.Paused:
			if sleepCtx(ctx, time.Second) {
				return
			}
			continue // user-paused: don't claim/execute
		case db.IsTerminal(row.Status):
			return // terminal: stop claiming leftover work
		case e.budgetBlocksClaim(ctx, row):
			if sleepCtx(ctx, time.Second) {
				return
			}
			continue // task budget below one more run: the planner settles
		}
		claimed := e.runWorkerStep(ctx, t, name, row, provider)
		if !claimed && sleepCtx(ctx, 800*time.Millisecond) {
			return
		}
	}
}

// budgetBlocksClaim reports whether the task tool budget is exhausted
// (ARTEX budgetBlocksClaim).
func (e *Engine) budgetBlocksClaim(ctx context.Context, row *db.Task) bool {
	if row.MaxTurns <= 0 {
		return false
	}
	spent, err := e.d.CountToolUses(ctx, row.ID)
	return err == nil && spent >= row.MaxTurns
}

// runWorkerStep claims one frontier item and runs it. Returns true if work
// was claimed (the loop then retries immediately).
func (e *Engine) runWorkerStep(ctx context.Context, t *Task, name string, row *db.Task, provider llm.Provider) bool {
	frontier, err := e.d.Frontier(ctx, t.id, 10)
	if err != nil {
		return false
	}
	for _, w := range frontier {
		token, ok, err := e.d.ClaimWork(ctx, w.ID)
		if err != nil {
			log.Printf("[airtex] %s claim #%d: %v", name, w.ID, err)
			continue
		}
		if !ok {
			continue // another worker won the CAS
		}
		log.Printf("[airtex] %s claimed work #%d (%s)", name, w.ID, w.Title)
		e.runWork(ctx, t, name, row, w, token, provider)
		return true
	}
	return false
}

// runWork executes one claimed work item and settles it (ARTEX §5.4-5.6):
// per-run cancellable context, claim heartbeat, terminal routing, fenced
// settlement, and always a planner wake.
func (e *Engine) runWork(ctx context.Context, t *Task, name string, row *db.Task, w *db.Node, token string, provider llm.Provider) {
	workCtx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)

	stopBeat := startClaimHeartbeat(e.d, workCtx, t.id, w.ID, token, func() {
		cancel(db.ErrClaimLost) // lease lost: abort; results would be void
	})
	defer stopBeat()

	maxTurns := e.opts.WorkMaxTurns
	if row.MaxWorkTurns > 0 && (maxTurns == 0 || row.MaxWorkTurns < maxTurns) {
		maxTurns = row.MaxWorkTurns
	}

	res, err := (&roles.Worker{
		DB:          e.d,
		TaskID:      t.id,
		Work:        w,
		Token:       token,
		Provider:    provider,
		Playbook:    e.playbookOn(ctx),
		Workspace:   row.Repo,
		MaxTurns:    maxTurns,
		MaxDuration: e.opts.WorkMaxDuration,
		Attachments: e.attachments(ctx, t.id),
	}).Execute(workCtx)

	// Terminal routing (ARTEX §5.6): claim lost -> roll back silently;
	// loop detection / MaxTurns / Timeout -> exhausted; error -> blocked;
	// clean -> done. Every path wakes the planner.
	state := "done"
	reason := ""
	cause := context.Cause(workCtx)
	switch {
	case errors.Is(cause, db.ErrClaimLost):
		log.Printf("[airtex] %s: work #%d claim lost, aborting", name, w.ID)
		return // swept or re-claimed; the new holder owns the row
	case errors.Is(cause, roles.ErrFailLoopDetected), errors.Is(cause, roles.ErrPollLoopDetected):
		state, reason = "exhausted", cause.Error()
	case res != nil && res.LoopErr != nil:
		state, reason = "exhausted", res.LoopErr.Error()
	case res != nil && (res.Reason == harness.ReasonMaxTurns || res.Reason == harness.ReasonTimeout):
		// "tried but not finished" — the planner may re-approach differently.
		state, reason = "exhausted", string(res.Reason)
	case err != nil:
		state, reason = "blocked", err.Error()
	case res != nil && res.Err != nil:
		state, reason = "blocked", res.Err.Error()
	case cause != nil && !errors.Is(cause, context.Canceled):
		state, reason = "blocked", cause.Error()
	case errors.Is(cause, context.Canceled):
		// engine/pause cancellation: roll the claim back to the frontier.
		state = "open"
	}

	won, serr := e.d.SettleClaim(context.Background(), w.ID, token, state)
	if serr != nil {
		log.Printf("[airtex] %s: settle work #%d -> %s: %v", name, w.ID, state, serr)
		return
	}
	if !won {
		log.Printf("[airtex] %s: work #%d settle fenced out (claim moved on)", name, w.ID)
		return
	}
	if reason != "" {
		e.d.SetBlockedReason(context.Background(), w.ID, reason)
	}
	log.Printf("[airtex] %s: work #%d settled %s", name, w.ID, state)
	e.emitActivity(db.Activity{TaskID: t.id, NodeID: w.ID, Kind: "result",
		Summary: "work #" + strconv.FormatInt(w.ID, 10) + " settled " + state, Detail: reason})
	if state != "open" {
		t.NotifyDone(w.ID)
	} else {
		t.Notify()
	}
}

// startClaimHeartbeat renews the lease every db.ClaimHeartbeatInterval; on a
// failed renewal it fires onLost (the run is cancelled — ARTEX
// startClaimHeartbeat / ErrIntentClaimLost learning).
func startClaimHeartbeat(d *db.DB, ctx context.Context, taskID, workID int64, token string, onLost func()) (stop func()) {
	done := make(chan struct{})
	go func() {
		tick := time.NewTicker(db.ClaimHeartbeatInterval)
		defer tick.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-done:
				return
			case <-tick.C:
				ok, err := d.RenewClaim(context.Background(), workID, token)
				if err != nil || !ok {
					onLost()
					return
				}
			}
		}
	}()
	return func() { close(done) }
}

func sleepCtx(ctx context.Context, d time.Duration) bool {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return true
	case <-t.C:
		return false
	}
}
