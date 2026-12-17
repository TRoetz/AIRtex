package roles

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/Autumn-27/norma/agentcore"
	"github.com/Autumn-27/norma/harness"
	"github.com/Autumn-27/norma/llm"
	"github.com/Autumn-27/norma/permission"
	"github.com/Autumn-27/norma/tool"

	"github.com/BaaRai/airtex/internal/db"
)

// WorkerResult is the terminal report of one work-item run. The engine
// routes it: clean -> done, loop detection / MaxTurns / Timeout -> exhausted,
// error -> blocked (ARTEX terminal-routing learning, §5.6).
type WorkerResult struct {
	Reason  harness.TerminalReason
	Text    string
	Err     error // model/infrastructure error
	LoopErr error // ErrFailLoopDetected / ErrPollLoopDetected
	Turns   int
}

// Worker executes exactly one claimed work item.
type Worker struct {
	DB          *db.DB
	TaskID      int64
	Work        *db.Node
	Token       string // claim token (fencing: settles only while valid)
	Provider    llm.Provider
	Workspace   string
	MaxTurns    int             // 0 = unlimited; clamped by the engine's budget
	MaxDuration time.Duration   // 0 = unlimited
	Attachments []AttachmentCtx // task attachments (images + extracted text)
	// Playbook is the opt-in engineering-playbook setting (settings area):
	// when off, agents get no playbook/deliver_solution tools or guidance.
	Playbook bool
}

// Execute runs the work item to a terminal reason.
func (w *Worker) Execute(ctx context.Context) (*WorkerResult, error) {
	wh, err := NewWorkspaceHook(w.Workspace)
	if err != nil {
		return nil, err
	}
	if w.Playbook {
		if err := EnsureSolutionsDir(w.Workspace); err != nil {
			return nil, err
		}
	}
	tools := append(defaultDevTools(), workspaceBashTool(w.Workspace))
	tools = append(tools, w.tools()...)

	sys := []string{workerSystemPrompt}
	if w.Playbook {
		sys = append(sys, workerPlaybookBlock)
	}
	sys = append(sys, renderWorkMandate(w.Work, w.Workspace))
	if len(w.Attachments) > 0 {
		sys = append(sys, RenderAttachmentContext(w.Attachments), attachmentNote)
	}
	opts := agentcore.Options{
		Provider:     w.Provider,
		SystemPrompt: sys,
		Tools:        tools,
		Hooks:        wh,
		// Policy is enforced in hooks + the DB layer, not the permission
		// pipeline (ARTEX learning): the guard hook blocks workspace escapes,
		// and every write-back is server-verified.
		PermissionMode: permission.ModeBypass,
		MaxTurns:       w.MaxTurns,
		MaxDuration:    w.MaxDuration,
		// Budget wrap-up (ARTEX settlement learning): on MaxTurns/MaxDuration
		// the run gets a bounded write-back round instead of vanishing.
		Settlement: &harness.Settlement{
			Prompt:   workerWrapupPrompt,
			MaxTurns: 2,
		},
		// Tool output is untrusted by construction: repo content can carry
		// prompt injection (ARTEX untrusted-boundary learning).
		UntrustedOutputBoundary: true,
		// Deterministic session id -> transcript resume on rerun (ARTEX
		// exp<exp>-worker-i<intent> learning).
		SessionID: fmt.Sprintf("airtex-t%d-w%d", w.TaskID, w.Work.ID),
	}
	sess := agentcore.NewSession(opts)
	defer sess.Close()

	start := time.Now()
	text, reason, err := captureRunSessionMsg(ctx, sess,
		FirstUserMessage("Execute the work item in the system-prompt mandate.", w.Attachments),
		"worker", w.TaskID, w.Work.ID,
		func(a db.Activity) (int64, error) { return w.DB.AddActivity(ctx, a) })

	res := &WorkerResult{Reason: reason, Text: text, Turns: sess.Usage().OutputTokens}
	switch {
	case err != nil && (err == ErrFailLoopDetected || strings.Contains(err.Error(), ErrFailLoopDetected.Error())):
		res.LoopErr = ErrFailLoopDetected
	case err != nil && (err == ErrPollLoopDetected || strings.Contains(err.Error(), ErrPollLoopDetected.Error())):
		res.LoopErr = ErrPollLoopDetected
	case err != nil:
		res.Err = err
	}
	_ = start
	return res, nil
}

func renderWorkMandate(work *db.Node, workspace string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "=== YOUR WORK ITEM (#%d) ===\n", work.ID)
	fmt.Fprintf(&b, "Title: %s\n\n%s\n", work.Title, work.Body)
	if work.GoalID != 0 {
		fmt.Fprintf(&b, "\nIt serves goal #%d.\n", work.GoalID)
	}
	fmt.Fprintf(&b, "\nWorkspace root: %s\n", workspace)
	fmt.Fprintf(&b, "Your work item id is #%d — pass it as node_id to record_evidence when binding runs to it.\n", work.ID)
	return b.String()
}

func defaultDevTools() []tool.CoreTool {
	return defaultDevToolsExcept("Bash")
}

// defaultDevToolsExcept returns the SDK defaults minus the named tools (the
// worker swaps Bash for the workspace-pinned variant).
func defaultDevToolsExcept(names ...string) []tool.CoreTool {
	skip := map[string]bool{}
	for _, n := range names {
		skip[n] = true
	}
	var out []tool.CoreTool
	for _, t := range tool.DefaultTools() {
		if !skip[t.Name()] {
			out = append(out, t)
		}
	}
	return out
}

// ---- worker tools ----------------------------------------------------------

func (w *Worker) tools() []tool.CoreTool {
	d := w.DB
	taskID, workID := w.TaskID, w.Work.ID
	tools := []tool.CoreTool{
		tool.Build(tool.Spec{
			Name:        "get_work_context",
			Description: "Your work item plus its goal, lineage, and related facts.",
			Schema:      obj(map[string]any{}),
			ReadOnly:    alwaysTrue, Concurrent: alwaysTrue,
			Run: func(ctx context.Context, in json.RawMessage, tc *tool.ToolContext) (tool.Result, error) {
				work, err := d.GetNode(ctx, workID)
				if err != nil {
					return toolErrf("%v", err), nil
				}
				var goal *db.Node
				if work.GoalID != 0 {
					goal, _ = d.GetNode(ctx, work.GoalID)
				}
				facts, _ := d.ListNodes(ctx, taskID, []string{db.KindFact}, "confirmed", 15)
				return jsonText(map[string]any{"work": work, "goal": goal, "recent_facts": facts}), nil
			},
		}),
		tool.Build(tool.Spec{
			Name: "record_fact",
			Description: "Record a durable observation. Evidence lines are verified verbatim against your recorded tool " +
				"output: provenance comes out 'recorded' only when every line matches; otherwise 'unverified' (cannot prove goals).",
			Schema: obj(map[string]any{
				"title":      str(""),
				"body":       str(""),
				"evidence":   strArray("verbatim lines from tool output you actually produced"),
				"confidence": str("observed|inferred|speculative"),
			}, "title", "body"),
			ReadOnly: alwaysFalse, Concurrent: alwaysTrue,
			Run: func(ctx context.Context, in json.RawMessage, tc *tool.ToolContext) (tool.Result, error) {
				var args struct {
					Title      string   `json:"title"`
					Body       string   `json:"body"`
					Evidence   []string `json:"evidence"`
					Confidence string   `json:"confidence"`
				}
				if err := decode(in, &args); err != nil {
					return toolErrf("%v", err), nil
				}
				if args.Confidence == "" {
					args.Confidence = "inferred"
				}
				switch args.Confidence {
				case "observed", "inferred", "speculative":
				default:
					return toolErrf("confidence must be observed|inferred|speculative"), nil
				}
				// Server-computed provenance (ARTEX record_fact learning):
				// the agent cannot launder an unproven claim.
				prov, verified := computeProvenance(ctx, d, taskID, workID, args.Evidence)
				f, err := d.AddNode(ctx, taskID, db.KindFact, args.Title, args.Body,
					db.NodeOpts{Provenance: prov, Confidence: args.Confidence})
				if err != nil {
					return toolErrf("%v", err), nil
				}
				d.AddEdge(ctx, taskID, workID, f.ID, "yields")
				return jsonText(map[string]any{
					"ok": true, "fact_id": f.ID, "provenance": prov,
					"evidence_verified": verified, "evidence_total": len(args.Evidence),
					"note": provenanceNote(prov),
				}), nil
			},
		}),
		tool.Build(tool.Spec{
			Name: "record_evidence",
			Description: "Bind a test/build/lint run to a node. The excerpt must appear verbatim in a recorded tool_result " +
				"(pass activity_id if known). This is how goals get proven.",
			Schema: obj(map[string]any{
				"node_id":   integer("fact/artifact/work node this run supports"),
				"kind":      str("test_run|build|lint|command"),
				"command":   str("the exact command run"),
				"exit_code": integer(""),
				"excerpt":   str("verbatim output lines proving the result"),
			}, "node_id", "kind", "command", "exit_code", "excerpt"),
			ReadOnly: alwaysFalse, Concurrent: alwaysTrue,
			Run: func(ctx context.Context, in json.RawMessage, tc *tool.ToolContext) (tool.Result, error) {
				var args struct {
					NodeID   int64  `json:"node_id"`
					Kind     string `json:"kind"`
					Command  string `json:"command"`
					ExitCode int    `json:"exit_code"`
					Excerpt  string `json:"excerpt"`
				}
				if err := decode(in, &args); err != nil {
					return toolErrf("%v", err), nil
				}
				switch args.Kind {
				case "test_run", "build", "lint", "command":
				default:
					return toolErrf("kind must be test_run|build|lint|command"), nil
				}
				node, err := d.GetNode(ctx, args.NodeID)
				if err != nil || node.TaskID != taskID {
					return toolErrf("node_id not found in this task"), nil
				}
				// Fail-closed verification against the audit trail.
				actID, err := db.VerifyEvidence(ctx, d, db.Evidence{
					TaskID: taskID, NodeID: args.NodeID, Kind: args.Kind,
					Command: args.Command, ExitCode: args.ExitCode, Excerpt: args.Excerpt,
				})
				if err != nil {
					return toolErrf("REFUSED: %v — run the command with Bash first so the output is recorded, "+
						"then bind the verbatim excerpt.", err), nil
				}
				id, err := d.AddEvidence(ctx, db.Evidence{
					TaskID: taskID, NodeID: args.NodeID, Kind: args.Kind,
					Command: args.Command, ExitCode: args.ExitCode, Excerpt: args.Excerpt,
				}, actID)
				if err != nil {
					return toolErrf("%v", err), nil
				}
				return jsonText(map[string]any{"ok": true, "evidence_id": id, "activity_id": actID}), nil
			},
		}),
		tool.Build(tool.Spec{
			Name:        "list_facts",
			Description: "List recorded facts across the task (shared memory).",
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
			Name: "search_traces",
			Description: "Keyword-search the audit trail of all work items (shared worker memory: other workers' " +
				"observations outlive them).",
			Schema:   obj(map[string]any{"query": str(""), "limit": integer("")}),
			ReadOnly: alwaysTrue, Concurrent: alwaysTrue,
			Run: func(ctx context.Context, in json.RawMessage, tc *tool.ToolContext) (tool.Result, error) {
				var args struct {
					Query string `json:"query"`
					Limit int    `json:"limit"`
				}
				if err := decode(in, &args); err != nil {
					return toolErrf("%v", err), nil
				}
				if args.Query == "" {
					return toolErrf("query is required"), nil
				}
				if args.Limit <= 0 || args.Limit > 100 {
					args.Limit = 20
				}
				acts, err := d.SearchActivities(ctx, taskID, args.Query, args.Limit)
				if err != nil {
					return toolErrf("%v", err), nil
				}
				return jsonText(acts), nil
			},
		}),
		tool.Build(tool.Spec{
			Name:        "node_detail",
			Description: "Full detail of one node: body, lineage, evidence.",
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
				if err != nil || n.TaskID != taskID {
					return toolErrf("node not found in this task"), nil
				}
				outEdges, _ := d.ListEdges(ctx, taskID, n.ID, "out", 50)
				inEdges, _ := d.ListEdges(ctx, taskID, n.ID, "in", 50)
				evidence, _ := d.ListEvidence(ctx, taskID, n.ID, 20)
				return jsonText(map[string]any{"node": n, "edges_out": outEdges, "edges_in": inEdges, "evidence": evidence}), nil
			},
		}),
		tool.Build(tool.Spec{
			Name:        "list_work",
			Description: "List work items by state (see what siblings are doing).",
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
	}
	if w.Playbook {
		tools = append(tools, playbookTool(), w.deliverSolutionTool())
	}
	return tools
}

func provenanceNote(prov string) string {
	if prov == "recorded" {
		return "provenance=recorded: eligible to prove goals."
	}
	return "provenance=unverified: evidence lines were not found verbatim in your recorded tool output. " +
		"Run the command and quote its real output; unverified facts cannot prove goals."
}
