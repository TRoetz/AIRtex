package roles

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/Autumn-27/norma/agentcore"
	"github.com/Autumn-27/norma/llm"
	"github.com/Autumn-27/norma/permission"
	"github.com/Autumn-27/norma/tool"

	"github.com/BaaRai/airtex/internal/db"
)

// Situation is one planner round's input: the rendered trigger queue (what
// changed since the last round), the graph overview, and budget notes. The
// planner is stateless per round — all continuity is in the DB (ARTEX
// §2.3 learning).
type Situation struct {
	Goal       string
	Triggers   []string // e.g. "work #12 settled done", "fact #34: ..."
	Overview   *db.Overview
	BudgetNote string // non-empty when the task budget forces wrap-up
}

// PlannerRound is the acceptance-contract outcome of one planning round.
type PlannerRound struct {
	AddedWork    int
	AddedGoals   int
	Waited       bool
	GoalsProved  int
	CompleteCall bool // goal_met was called (and accepted)
	Text         string
}

// Planner runs one planning round as a Norma agent session.
type Planner struct {
	DB          *db.DB
	TaskID      int64
	Provider    llm.Provider
	MaxTurns    int
	Workspace   string
	Attachments []AttachmentCtx // task attachments (images + extracted text)
	// Playbook is the opt-in engineering-playbook setting (settings area).
	Playbook bool
}

// Plan runs one round. The round-acceptance contract (the round must dispatch,
// park, or complete — ARTEX §4.5) is enforced by the ENGINE from the returned
// counters; this method only reports what happened.
func (p *Planner) Plan(ctx context.Context, sit Situation) (*PlannerRound, error) {
	round := &PlannerRound{}

	sys := []string{plannerSystemPrompt}
	if p.Playbook {
		sys = append(sys, plannerPlaybookBlock)
	}
	sys = append(sys, renderSituation(sit))
	if len(p.Attachments) > 0 {
		sys = append(sys, RenderAttachmentContext(p.Attachments), attachmentNote)
	}
	opts := agentcore.Options{
		Provider:       p.Provider,
		SystemPrompt:   sys,
		Tools:          p.tools(round),
		PermissionMode: permission.ModeBypass, // graph-only role; real policy lives in the DB layer
		MaxTurns:       p.MaxTurns,
		SessionID:      fmt.Sprintf("airtex-t%d-planner", p.TaskID),
	}
	sess := agentcore.NewSession(opts)
	defer sess.Close()

	text, _, err := captureRunSessionMsg(ctx, sess, FirstUserMessage("Plan the next round.", p.Attachments),
		"planner", p.TaskID, 0,
		func(a db.Activity) (int64, error) { return p.DB.AddActivity(ctx, a) })
	round.Text = text
	if err != nil {
		return round, err
	}
	return round, nil
}

func renderSituation(sit Situation) string {
	var b strings.Builder
	b.WriteString("=== SITUATION ===\n")
	fmt.Fprintf(&b, "Task goal: %s\n", sit.Goal)
	if len(sit.Triggers) > 0 {
		b.WriteString("\nWhat changed since the last round (trigger queue):\n")
		for _, t := range sit.Triggers {
			fmt.Fprintf(&b, "- %s\n", t)
		}
	}
	if sit.Overview != nil {
		o := sit.Overview
		b.WriteString("\nGoals:\n")
		for _, g := range o.Goals {
			fmt.Fprintf(&b, "- #%d [%s] %s\n", g.ID, g.State, g.Title)
		}
		b.WriteString(fmt.Sprintf("\nWork: %d open (frontier), %d running, %d done, %d blocked, %d exhausted\n",
			o.FrontierOpen, o.WorkCounts["running"], o.WorkCounts["done"], o.WorkCounts["blocked"], o.WorkCounts["exhausted"]))
		for _, w := range o.OpenWork {
			fmt.Fprintf(&b, "- open: #%d (priority %d, goal #%d) %s\n", w.ID, w.Priority, w.GoalID, w.Title)
		}
		for _, w := range o.RunningWork {
			fmt.Fprintf(&b, "- running: #%d %s\n", w.ID, w.Title)
		}
		if len(o.RecentFacts) > 0 {
			b.WriteString("\nRecent facts:\n")
			for _, f := range o.RecentFacts {
				prov := f.Provenance
				if prov == "" {
					prov = "?"
				}
				fmt.Fprintf(&b, "- #%d [%s/%s] %s\n", f.ID, prov, f.Confidence, f.Title)
			}
		}
		if len(o.Artifacts) > 0 {
			b.WriteString("\nArtifacts:\n")
			for _, a := range o.Artifacts {
				fmt.Fprintf(&b, "- #%d %s\n", a.ID, a.Title)
			}
		}
	}
	if sit.BudgetNote != "" {
		fmt.Fprintf(&b, "\nBUDGET: %s\n", sit.BudgetNote)
	}
	return b.String()
}

// ---- planner tools ---------------------------------------------------------

func (p *Planner) tools(round *PlannerRound) []tool.CoreTool {
	d := p.DB
	taskID := p.TaskID
	tools := []tool.CoreTool{
		tool.Build(tool.Spec{
			Name:        "add_work",
			Description: "Dispatch one work item to a worker. Must cite an open goal (goal_id).",
			Schema: obj(map[string]any{
				"title":    str("short imperative title"),
				"body":     str("full context a fresh engineer needs: files, constraints, acceptance criteria"),
				"goal_id":  integer("id of the open goal this serves"),
				"priority": integer("higher runs first; default 0"),
			}, "title", "body", "goal_id"),
			ReadOnly:   alwaysFalse,
			Concurrent: alwaysTrue,
			Run: func(ctx context.Context, in json.RawMessage, tc *tool.ToolContext) (tool.Result, error) {
				var args struct {
					Title    string `json:"title"`
					Body     string `json:"body"`
					GoalID   int64  `json:"goal_id"`
					Priority int    `json:"priority"`
				}
				if err := decode(in, &args); err != nil {
					return toolErrf("%v", err), nil
				}
				goal, err := d.GetNode(ctx, args.GoalID)
				if err != nil {
					return toolErrf("goal_id not found: %v", err), nil
				}
				if goal.Kind != db.KindGoal || goal.State != "open" {
					return toolErrf("goal #%d is not open (kind=%s state=%s); work must serve an open goal",
						goal.ID, goal.Kind, goal.State), nil
				}
				w, err := d.AddNode(ctx, taskID, db.KindWork, args.Title, args.Body,
					db.NodeOpts{Priority: args.Priority, GoalID: args.GoalID})
				if err != nil {
					return toolErrf("%v", err), nil
				}
				d.AddEdge(ctx, taskID, goal.ID, w.ID, "spawns")
				round.AddedWork++
				return jsonText(map[string]any{"ok": true, "work_id": w.ID}), nil
			},
		}),
		tool.Build(tool.Spec{
			Name:        "add_goal",
			Description: "Add or refine a goal mid-flight.",
			Schema: obj(map[string]any{
				"title": str(""), "body": str(""),
			}, "title"),
			ReadOnly: alwaysFalse, Concurrent: alwaysTrue,
			Run: func(ctx context.Context, in json.RawMessage, tc *tool.ToolContext) (tool.Result, error) {
				var args struct {
					Title string `json:"title"`
					Body  string `json:"body"`
				}
				if err := decode(in, &args); err != nil {
					return toolErrf("%v", err), nil
				}
				g, err := d.AddNode(ctx, taskID, db.KindGoal, args.Title, args.Body, db.NodeOpts{})
				if err != nil {
					return toolErrf("%v", err), nil
				}
				round.AddedGoals++
				return jsonText(map[string]any{"ok": true, "goal_id": g.ID}), nil
			},
		}),
		tool.Build(tool.Spec{
			Name:        "prove_goal",
			Description: "Close a goal with server-verified evidence. Fail-closed: the work item must be done AND carry passing evidence or a recorded fact.",
			Schema: obj(map[string]any{
				"goal_id": integer(""), "work_id": integer("the done work item that produced the evidence"),
				"reason": str("why this evidence satisfies the goal"),
			}, "goal_id", "work_id", "reason"),
			ReadOnly: alwaysFalse, Concurrent: alwaysTrue,
			Run: func(ctx context.Context, in json.RawMessage, tc *tool.ToolContext) (tool.Result, error) {
				var args struct {
					GoalID int64  `json:"goal_id"`
					WorkID int64  `json:"work_id"`
					Reason string `json:"reason"`
				}
				if err := decode(in, &args); err != nil {
					return toolErrf("%v", err), nil
				}
				goal, err := d.GetNode(ctx, args.GoalID)
				if err != nil || goal.Kind != db.KindGoal {
					return toolErrf("goal not found"), nil
				}
				if goal.State != "open" {
					return toolErrf("goal #%d is already %s", goal.ID, goal.State), nil
				}
				work, err := d.GetNode(ctx, args.WorkID)
				if err != nil || work.Kind != db.KindWork {
					return toolErrf("work not found"), nil
				}
				if work.State != "done" {
					return toolErrf("work #%d is %q, not done — goals close on finished, verified work only",
						work.ID, work.State), nil
				}
				// Fail-closed proof gate (ARTEX prove_goal learning): passing
				// evidence bound to the work, or a recorded-provenance fact.
				passing, err := d.HasPassingEvidence(ctx, taskID, work.ID)
				if err != nil {
					return toolErrf("%v", err), nil
				}
				recorded := false
				if !passing {
					facts, err := d.ListEdges(ctx, taskID, work.ID, "out", 100)
					if err != nil {
						return toolErrf("%v", err), nil
					}
					for _, e := range facts {
						if e.Rel != "yields" {
							continue
						}
						f, err := d.GetNode(ctx, e.Dst)
						if err == nil && f.Kind == db.KindFact && f.Provenance == "recorded" {
							recorded = true
							break
						}
					}
				}
				if !passing && !recorded {
					return toolErrf("REFUSED (fail-closed): work #%d has no passing evidence (test/build exit 0) "+
						"and no recorded-provenance fact. Run the tests and record_evidence, or record a fact with "+
						"verbatim evidence lines. Goals never close on assertion.", work.ID), nil
				}
				if err := d.SetNodeState(ctx, goal.ID, "met"); err != nil {
					return toolErrf("%v", err), nil
				}
				d.AddEdge(ctx, taskID, work.ID, goal.ID, "proves")
				d.AddActivity(ctx, db.Activity{TaskID: taskID, Role: "planner", Kind: "text",
					Summary: fmt.Sprintf("goal #%d proven by work #%d", goal.ID, work.ID), Detail: args.Reason})
				round.GoalsProved++
				return jsonText(map[string]any{"ok": true, "goal_id": goal.ID, "state": "met"}), nil
			},
		}),
		tool.Build(tool.Spec{
			Name:        "goal_met",
			Description: "Declare the whole task complete. Refused while any goal is open.",
			Schema:      obj(map[string]any{"reason": str("")}, "reason"),
			ReadOnly:    alwaysFalse, Concurrent: alwaysTrue,
			Run: func(ctx context.Context, in json.RawMessage, tc *tool.ToolContext) (tool.Result, error) {
				open, _, _, err := d.CountGoals(ctx, taskID)
				if err != nil {
					return toolErrf("%v", err), nil
				}
				if open > 0 {
					return toolErrf("REFUSED: %d goal(s) still open. Prove each with prove_goal first.", open), nil
				}
				active, err := d.HasActiveWork(ctx, taskID)
				if err != nil {
					return toolErrf("%v", err), nil
				}
				if active {
					return toolErrf("REFUSED: work is still open or running. Let it settle first."), nil
				}
				round.CompleteCall = true
				return jsonText(map[string]any{"ok": true, "task": "complete"}), nil
			},
		}),
		tool.Build(tool.Spec{
			Name:        "report_planning_wait",
			Description: "Park specific open work items until a later round (prerequisites not ready).",
			Schema: obj(map[string]any{
				"work_ids":      intArray("open work item ids to park"),
				"reason":        str("why they cannot run yet"),
				"after_seconds": integer("re-evaluate after this many seconds (default 300)"),
			}, "work_ids", "reason"),
			ReadOnly: alwaysFalse, Concurrent: alwaysTrue,
			Run: func(ctx context.Context, in json.RawMessage, tc *tool.ToolContext) (tool.Result, error) {
				var args struct {
					WorkIDs      []int64 `json:"work_ids"`
					Reason       string  `json:"reason"`
					AfterSeconds int     `json:"after_seconds"`
				}
				if err := decode(in, &args); err != nil {
					return toolErrf("%v", err), nil
				}
				if args.AfterSeconds <= 0 {
					args.AfterSeconds = 300
				}
				until := time.Now().Add(time.Duration(args.AfterSeconds) * time.Second).UnixMilli()
				for _, id := range args.WorkIDs {
					w, err := d.GetNode(ctx, id)
					if err != nil || w.Kind != db.KindWork {
						return toolErrf("work #%d not found", id), nil
					}
					if w.State != "open" {
						return toolErrf("work #%d is %q, only open work can be parked", id, w.State), nil
					}
					if err := d.SetNotBefore(ctx, id, until); err != nil {
						return toolErrf("%v", err), nil
					}
				}
				round.Waited = true
				return jsonText(map[string]any{"ok": true, "parked": len(args.WorkIDs), "until_ms": until}), nil
			},
		}),
		tool.Build(tool.Spec{
			Name:        "graph_overview",
			Description: "The current world: goals, work, facts, artifacts, counts.",
			Schema:      obj(map[string]any{}),
			ReadOnly:    alwaysTrue, Concurrent: alwaysTrue,
			Run: func(ctx context.Context, in json.RawMessage, tc *tool.ToolContext) (tool.Result, error) {
				o, err := d.Overview(ctx, taskID)
				if err != nil {
					return toolErrf("%v", err), nil
				}
				return jsonText(o), nil
			},
		}),
		tool.Build(tool.Spec{
			Name:        "list_facts",
			Description: "List recorded facts (newest first).",
			Schema:      obj(map[string]any{"limit": integer("")}),
			ReadOnly:    alwaysTrue, Concurrent: alwaysTrue,
			Run: func(ctx context.Context, in json.RawMessage, tc *tool.ToolContext) (tool.Result, error) {
				var args struct {
					Limit int `json:"limit"`
				}
				decode(in, &args)
				if args.Limit <= 0 || args.Limit > 100 {
					args.Limit = 30
				}
				facts, err := d.ListNodes(ctx, taskID, []string{db.KindFact}, "confirmed", args.Limit)
				if err != nil {
					return toolErrf("%v", err), nil
				}
				return jsonText(facts), nil
			},
		}),
		tool.Build(tool.Spec{
			Name:        "list_work",
			Description: "List work items by state.",
			Schema: obj(map[string]any{
				"state": str("open|running|done|blocked|exhausted|stopped; empty = all"),
				"limit": integer(""),
			}),
			ReadOnly: alwaysTrue, Concurrent: alwaysTrue,
			Run: func(ctx context.Context, in json.RawMessage, tc *tool.ToolContext) (tool.Result, error) {
				var args struct {
					State string `json:"state"`
					Limit int    `json:"limit"`
				}
				decode(in, &args)
				if args.Limit <= 0 || args.Limit > 100 {
					args.Limit = 30
				}
				works, err := d.ListNodes(ctx, taskID, []string{db.KindWork}, args.State, args.Limit)
				if err != nil {
					return toolErrf("%v", err), nil
				}
				return jsonText(works), nil
			},
		}),
		tool.Build(tool.Spec{
			Name:        "node_detail",
			Description: "Full detail of one node: body, lineage edges, evidence.",
			Schema:      obj(map[string]any{"id": integer("")}, "id"),
			ReadOnly:    alwaysTrue, Concurrent: alwaysTrue,
			Run: func(ctx context.Context, in json.RawMessage, tc *tool.ToolContext) (tool.Result, error) {
				var args struct {
					ID int64 `json:"id"`
				}
				if err := decode(in, &args); err != nil {
					return toolErrf("%v", err), nil
				}
				n, err := d.GetNode(ctx, args.ID)
				if err != nil {
					return toolErrf("%v", err), nil
				}
				outEdges, _ := d.ListEdges(ctx, taskID, n.ID, "out", 50)
				inEdges, _ := d.ListEdges(ctx, taskID, n.ID, "in", 50)
				evidence, _ := d.ListEvidence(ctx, taskID, n.ID, 20)
				return jsonText(map[string]any{
					"node": n, "edges_out": outEdges, "edges_in": inEdges, "evidence": evidence,
				}), nil
			},
		}),
	}
	if p.Playbook {
		tools = append(tools, playbookTool())
	}
	return tools
}

func alwaysTrue(json.RawMessage) bool  { return true }
func alwaysFalse(json.RawMessage) bool { return false }
