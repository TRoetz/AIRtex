package loop

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Autumn-27/norma/llm"

	"github.com/BaaRai/airtex/internal/db"
	"github.com/BaaRai/airtex/internal/mockllm"
)

// TestEndToEndLoop is the money test: a full autonomous run against a
// scripted LLM — planner dispatches work, a worker executes it with real
// tool calls (Bash via PowerShell on Windows), records verified evidence,
// the planner proves the goal, and the task settles done. No network, no
// real model: the mock replays canned turns through Norma's real streaming
// protocol, so every layer (engine, roles, capture, guards, store) is
// exercised.
func TestEndToEndLoop(t *testing.T) {
	ctx := context.Background()

	ws := t.TempDir()
	if err := os.WriteFile(filepath.Join(ws, "hello.txt"), []byte("hello\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	d, err := db.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()

	// Deterministic ids: task 1, goal node 1, the planner's add_work creates
	// work node 2.
	planner := mockllm.New(
		// Round 1: dispatch the work item.
		mockllm.Turn{ToolCalls: []mockllm.ToolCall{{
			Name: "add_work",
			Input: map[string]any{
				"title":   "prove the hello fixture",
				"body":    "Read hello.txt and run a command proving its content, then record evidence.",
				"goal_id": 1,
			},
		}}},
		// Round 1 continues (the harness calls again after the tool result):
		// attempt an early prove — must be refused (work not done yet), which
		// also proves the fail-closed gate live.
		mockllm.Turn{ToolCalls: []mockllm.ToolCall{{
			Name:  "prove_goal",
			Input: map[string]any{"goal_id": 1, "work_id": 2, "reason": "eager"},
		}}},
		mockllm.Turn{Text: "Work dispatched; proof refused while it runs — waiting for the settle trigger."},
		// Round 2 (woken by NotifyDone): prove for real, then stop.
		mockllm.Turn{ToolCalls: []mockllm.ToolCall{{
			Name: "prove_goal",
			Input: map[string]any{
				"goal_id": 1, "work_id": 2,
				"reason": "work #2 is done with passing test evidence bound",
			},
		}}},
		mockllm.Turn{Text: "Goal proven with verified evidence; task complete."},
	)

	worker := mockllm.New(
		// Turn 1: run a real command (its output is recorded as an activity).
		mockllm.Turn{ToolCalls: []mockllm.ToolCall{{
			Name:  "Bash",
			Input: map[string]any{"command": "echo AIRTEX-E2E-PASS"},
		}}},
		// Turn 2: bind the evidence — excerpt must match the recorded output.
		mockllm.Turn{ToolCalls: []mockllm.ToolCall{{
			Name: "record_evidence",
			Input: map[string]any{
				"node_id":   2,
				"kind":      "test_run",
				"command":   "echo AIRTEX-E2E-PASS",
				"exit_code": 0,
				"excerpt":   "AIRTEX-E2E-PASS",
			},
		}}},
		// Turn 3: record a fact quoting the real output (provenance=recorded).
		mockllm.Turn{ToolCalls: []mockllm.ToolCall{{
			Name: "record_fact",
			Input: map[string]any{
				"title":      "hello fixture proof command passes",
				"body":       "The proof command emits AIRTEX-E2E-PASS with exit 0.",
				"evidence":   []string{"AIRTEX-E2E-PASS"},
				"confidence": "observed",
			},
		}}},
		mockllm.Turn{Text: "Work complete: command run, evidence and fact recorded."},
	)

	routed := &mockllm.Routed{}
	routed.Route("PLANNER of an autonomous", planner)
	routed.Route("WORKER of an autonomous", worker)

	resolve := func(context.Context) (llm.Provider, error) { return routed, nil }
	eng := New(d, resolve, Options{Workers: 2, Debounce: 50 * time.Millisecond, Heartbeat: 30 * time.Second})

	task, err := eng.CreateTask(ctx, "e2e", "verify the e2e fixture", ws)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(eng.StopAll)

	// Wait for the task to reach a terminal state.
	deadline := time.Now().Add(90 * time.Second)
	var status string
	for time.Now().Before(deadline) {
		row, err := d.GetTask(ctx, task.ID())
		if err != nil {
			t.Fatal(err)
		}
		status = row.Status
		if db.IsTerminal(status) {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if status != "done" {
		ov, _ := d.Overview(ctx, task.ID())
		t.Fatalf("task status = %q, want done (goals=%+v workCounts=%v)", status, ov.Goals, ov.WorkCounts)
	}

	// Goal met.
	goal, err := d.GetNode(ctx, 1)
	if err != nil || goal.State != "met" {
		t.Fatalf("goal: %+v err=%v", goal, err)
	}
	// Work done.
	work, err := d.GetNode(ctx, 2)
	if err != nil || work.State != "done" {
		t.Fatalf("work: %+v err=%v", work, err)
	}
	// Evidence recorded and verified (exit 0).
	ev, err := d.ListEvidence(ctx, task.ID(), 0, 10)
	if err != nil || len(ev) == 0 || ev[0].ExitCode != 0 {
		t.Fatalf("evidence: %+v err=%v", ev, err)
	}
	// The fact came out provenance=recorded (server-computed from the real
	// Bash output — the laundering path is closed).
	facts, _ := d.ListNodes(ctx, task.ID(), []string{db.KindFact}, "confirmed", 10)
	if len(facts) == 0 {
		t.Fatal("no facts recorded")
	}
	if facts[0].Provenance != "recorded" {
		t.Fatalf("fact provenance = %q, want recorded", facts[0].Provenance)
	}
	// Audit trail: the Bash tool_use and its tool_result are recorded.
	uses, _ := d.SearchActivities(ctx, task.ID(), "AIRTEX-E2E-PASS", 20)
	if len(uses) == 0 {
		t.Fatal("audit trail missing the command output")
	}
	// Both mock scripts were fully consumed: the eager prove_goal refusal
	// happened and round 2 proved for real.
	if planner.Consumed() < 4 {
		t.Fatalf("planner consumed %d turns, want >=4", planner.Consumed())
	}
}
