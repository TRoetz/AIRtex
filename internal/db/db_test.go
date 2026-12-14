package db

import (
	"context"
	"testing"
	"time"
)

func openTestDB(t *testing.T) *DB {
	t.Helper()
	d, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	return d
}

func mkTask(t *testing.T) *Task {
	t.Helper()
	d, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	task, err := d.CreateTask(context.Background(), "d", "g", TaskOpts{Repo: "."})
	if err != nil {
		t.Fatal(err)
	}
	return task
}

func TestTaskStatusTerminalFirstWriterWins(t *testing.T) {
	ctx := context.Background()
	task := mkTask(t)
	d, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	task, err = d.CreateTask(ctx, "d", "g", TaskOpts{})
	if err != nil {
		t.Fatal(err)
	}
	won, err := d.SetTaskStatusGuarded(ctx, task.ID, "done")
	if err != nil || !won {
		t.Fatalf("first terminal write: won=%v err=%v", won, err)
	}
	won, err = d.SetTaskStatusGuarded(ctx, task.ID, "timeout")
	if err != nil || won {
		t.Fatalf("second terminal write must lose: won=%v err=%v", won, err)
	}
	got, _ := d.GetTask(ctx, task.ID)
	if got.Status != "done" {
		t.Fatalf("status = %q, want done", got.Status)
	}
	if !IsTerminal(got.Status) {
		t.Fatal("done must be terminal")
	}
}

func TestClaimCASExclusiveAndFenced(t *testing.T) {
	ctx := context.Background()
	d := openTestDB(t)
	task, _ := d.CreateTask(ctx, "d", "g", TaskOpts{})
	w, _ := d.AddNode(ctx, task.ID, KindWork, "w1", "body", NodeOpts{Priority: 5})

	// Two racers: exactly one wins.
	tokA, okA, err := d.ClaimWork(ctx, w.ID)
	if err != nil || !okA {
		t.Fatalf("first claim: ok=%v err=%v", okA, err)
	}
	_, okB, err := d.ClaimWork(ctx, w.ID)
	if err != nil || okB {
		t.Fatalf("second claim must lose: ok=%v err=%v", okB, err)
	}

	// Settlement is fenced on the token: wrong token cannot settle.
	won, err := d.SettleClaim(ctx, w.ID, "wrong-token", "done")
	if err != nil || won {
		t.Fatalf("fenced settle with wrong token: won=%v err=%v", won, err)
	}
	n, _ := d.GetNode(ctx, w.ID)
	if n.State != "running" {
		t.Fatalf("state after fenced-out settle = %q, want running", n.State)
	}

	// Right token settles.
	won, err = d.SettleClaim(ctx, w.ID, tokA, "done")
	if err != nil || !won {
		t.Fatalf("fenced settle with right token: won=%v err=%v", won, err)
	}
	n, _ = d.GetNode(ctx, w.ID)
	if n.State != "done" || n.ClaimToken != "" {
		t.Fatalf("after settle: state=%q token=%q", n.State, n.ClaimToken)
	}
}

func TestClaimExpirySweepAndRollback(t *testing.T) {
	ctx := context.Background()
	d := openTestDB(t)
	task, _ := d.CreateTask(ctx, "d", "g", TaskOpts{})
	w, _ := d.AddNode(ctx, task.ID, KindWork, "w1", "", NodeOpts{})
	tok, ok, _ := d.ClaimWork(ctx, w.ID)
	if !ok {
		t.Fatal("claim failed")
	}

	// Simulate a dead worker: force the lease into the past, then sweep.
	if _, err := d.Handle().ExecContext(ctx,
		`UPDATE nodes SET claim_expires_at=? WHERE id=?`, 1, w.ID); err != nil {
		t.Fatal(err)
	}
	// Renewal must fail (claim lost).
	renewed, err := d.RenewClaim(ctx, w.ID, tok)
	if err != nil || renewed {
		t.Fatalf("renew after expiry: renewed=%v err=%v", renewed, err)
	}
	// Stale worker tries to settle: fenced out.
	won, _ := d.SettleClaim(ctx, w.ID, tok, "done")
	if won {
		t.Fatal("stale worker must not settle")
	}
	got, _ := d.GetNode(ctx, w.ID)
	if got.State != "running" {
		t.Fatalf("state = %q, want running (pre-sweep)", got.State)
	}
	// Sweep returns it to the frontier.
	nReset, err := d.ResetExpiredClaims(ctx, task.ID)
	if err != nil || nReset != 1 {
		t.Fatalf("sweep: n=%d err=%v", nReset, err)
	}
	got, _ = d.GetNode(ctx, w.ID)
	if got.State != "open" || got.ClaimToken != "" {
		t.Fatalf("after sweep: state=%q token=%q", got.State, got.ClaimToken)
	}
	// Re-claimable by someone else.
	tok2, ok2, _ := d.ClaimWork(ctx, w.ID)
	if !ok2 || tok2 == tok {
		t.Fatal("re-claim after sweep failed")
	}
}

func TestFrontierOrderingAndNotBefore(t *testing.T) {
	ctx := context.Background()
	d := openTestDB(t)
	task, _ := d.CreateTask(ctx, "d", "g", TaskOpts{})
	low, _ := d.AddNode(ctx, task.ID, KindWork, "low", "", NodeOpts{Priority: 1})
	high, _ := d.AddNode(ctx, task.ID, KindWork, "high", "", NodeOpts{Priority: 9})
	parked, _ := d.AddNode(ctx, task.ID, KindWork, "parked", "", NodeOpts{Priority: 9})
	if err := d.SetNotBefore(ctx, parked.ID, time.Now().Add(time.Hour).UnixMilli()); err != nil {
		t.Fatal(err)
	}
	fr, err := d.Frontier(ctx, task.ID, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(fr) != 2 || fr[0].ID != high.ID || fr[1].ID != low.ID {
		t.Fatalf("frontier = %v, want [high low] (parked excluded)", fr)
	}
	runnable, _ := d.HasRunnableWork(ctx, task.ID)
	if !runnable {
		t.Fatal("task must have runnable work")
	}
}

func TestEvidenceVerificationFailClosed(t *testing.T) {
	ctx := context.Background()
	d := openTestDB(t)
	task, _ := d.CreateTask(ctx, "d", "g", TaskOpts{})
	w, _ := d.AddNode(ctx, task.ID, KindWork, "w1", "", NodeOpts{})
	f, _ := d.AddNode(ctx, task.ID, KindFact, "f1", "tests pass", NodeOpts{})

	// The agent recorded real output.
	actID, err := d.AddActivity(ctx, Activity{
		TaskID: task.ID, NodeID: w.ID, Kind: "tool_result", Tool: "Bash",
		Summary: "go test", Detail: "ok  example/pkg  0.42s\nPASS", IsError: false,
	})
	if err != nil {
		t.Fatal(err)
	}

	// Honest binding verifies.
	gotID, err := VerifyEvidence(ctx, d, Evidence{
		TaskID: task.ID, NodeID: f.ID, Kind: "test_run",
		Command: "go test ./...", ExitCode: 0, Excerpt: "PASS", ActivityID: actID,
	})
	if err != nil || gotID != actID {
		t.Fatalf("honest binding: id=%d err=%v", gotID, err)
	}

	// Laundered binding is refused: excerpt not in the recorded output.
	_, err = VerifyEvidence(ctx, d, Evidence{
		TaskID: task.ID, NodeID: f.ID, Kind: "test_run",
		Command: "go test ./...", ExitCode: 0, Excerpt: "ALL TESTS GREEN", ActivityID: actID,
	})
	if err == nil {
		t.Fatal("laundered evidence must be refused")
	}

	// Binding to a foreign activity id is refused.
	_, err = VerifyEvidence(ctx, d, Evidence{
		TaskID: task.ID, NodeID: f.ID, Kind: "test_run",
		Command: "go test", Excerpt: "PASS", ActivityID: actID + 999,
	})
	if err == nil {
		t.Fatal("foreign activity binding must be refused")
	}
}

func TestPlannerRetryLadder(t *testing.T) {
	ctx := context.Background()
	now := time.Now()
	d := openTestDB(t)
	task, _ := d.CreateTask(ctx, "d", "g", TaskOpts{})

	allowed, _ := d.PlanningAllowed(ctx, task.ID, now)
	if !allowed {
		t.Fatal("fresh task must allow planning")
	}
	d1, err := d.RecordPlanningFailure(ctx, task.ID, now)
	if err != nil || d1 != 30*time.Second {
		t.Fatalf("first failure backoff = %v err=%v", d1, err)
	}
	allowed, _ = d.PlanningAllowed(ctx, task.ID, now)
	if allowed {
		t.Fatal("retrying state must block immediately")
	}
	allowed, _ = d.PlanningAllowed(ctx, task.ID, now.Add(31*time.Second))
	if !allowed {
		t.Fatal("retrying state must unblock past next_check")
	}
	d.RecordPlanningFailure(ctx, task.ID, now.Add(31*time.Second))
	d.RecordPlanningFailure(ctx, task.ID, now.Add(31*time.Second))
	ps, _ := d.PlanningStateFor(ctx, task.ID)
	if ps.State != "needs_attention" || ps.Failures != 3 {
		t.Fatalf("after 3 failures: %+v", ps)
	}
	allowed, _ = d.PlanningAllowed(ctx, task.ID, now.Add(time.Hour))
	if allowed {
		t.Fatal("needs_attention must block")
	}
	if err := d.ClearPlanningFailure(ctx, task.ID); err != nil {
		t.Fatal(err)
	}
	allowed, _ = d.PlanningAllowed(ctx, task.ID, now)
	if !allowed {
		t.Fatal("cleared ladder must allow planning")
	}
}
