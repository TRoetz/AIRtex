package roles

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/Autumn-27/norma/tool"

	"github.com/BaaRai/airtex/internal/db"
)

func TestFailLoopDetector(t *testing.T) {
	d := newFailLoopDetector()
	in := json.RawMessage(`{"command":"cat /nope"}`)
	out := "No such file"
	framed := "<<<UNTRUSTED_OUTPUT aaaa1111>>>>\n" + out + "\n<<<END_UNTRUSTED_OUTPUT aaaa1111>>>>"

	if d.observe("Bash", in, out, true) {
		t.Fatal("fired on 1st")
	}
	if d.observe("Bash", in, framed, true) {
		t.Fatal("fired on 2nd (nonce framing must be stripped, not counted twice)")
	}
	// The framed and unframed outputs hash the same after fence stripping,
	// so this is the 3rd identical failure -> fire.
	if !d.observe("Bash", in, out, true) {
		t.Fatal("did not fire on 3rd identical failure")
	}
	// A different input never fires.
	d2 := newFailLoopDetector()
	d2.observe("Bash", json.RawMessage(`{"command":"a"}`), "err", true)
	d2.observe("Bash", json.RawMessage(`{"command":"b"}`), "err", true)
	if d2.observe("Bash", json.RawMessage(`{"command":"c"}`), "err", true) {
		t.Fatal("distinct inputs must not collide")
	}
	// Successes never fire.
	d3 := newFailLoopDetector()
	for range 5 {
		d3.observe("Bash", in, out, false)
	}
}

func TestPollLoopDetector(t *testing.T) {
	d := newPollLoopDetector()
	in := json.RawMessage(`{"file_path":"x"}`)
	for i := range 2 {
		if d.observe("Read", in, "same content") {
			t.Fatalf("fired early at %d", i)
		}
	}
	if !d.observe("Read", in, "same content") {
		t.Fatal("did not fire on 3rd identical poll")
	}
	// Non-read-only tools are not polls.
	d2 := newPollLoopDetector()
	for range 5 {
		if d2.observe("Bash", in, "same") {
			t.Fatal("Bash is not a read-only poll")
		}
	}
	// Changed output resets the collision.
	d3 := newPollLoopDetector()
	d3.observe("Grep", in, "a")
	d3.observe("Grep", in, "b")
	if d3.observe("Grep", in, "c") {
		t.Fatal("changing output must not fire")
	}
}

func TestCanonicalInputKeyOrder(t *testing.T) {
	a := canonicalInput(json.RawMessage(`{"b":2,"a":1}`))
	b := canonicalInput(json.RawMessage(`{"a":1,"b":2}`))
	if a != b {
		t.Fatalf("key order must not matter: %q vs %q", a, b)
	}
	if !strings.Contains(a, `"a":1`) {
		t.Fatalf("canonical render wrong: %q", a)
	}
}

func TestComputeProvenance(t *testing.T) {
	ctx := context.Background()
	d, err := db.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	task, _ := d.CreateTask(ctx, "d", "g", db.TaskOpts{})
	w, _ := d.AddNode(ctx, task.ID, db.KindWork, "w", "", db.NodeOpts{})
	_, err = d.AddActivity(ctx, db.Activity{
		TaskID: task.ID, NodeID: w.ID, Kind: "tool_result", Tool: "Bash",
		Detail: "PASS\nok example 0.4s",
	})
	if err != nil {
		t.Fatal(err)
	}

	prov, verified := computeProvenance(ctx, d, task.ID, w.ID, []string{"PASS", "ok example 0.4s"})
	if prov != "recorded" || verified != 2 {
		t.Fatalf("honest evidence: prov=%q verified=%d", prov, verified)
	}

	prov, _ = computeProvenance(ctx, d, task.ID, w.ID, []string{"PASS", "ALL GREEN ALWAYS"})
	if prov != "unverified" {
		t.Fatalf("laundered line must yield unverified, got %q", prov)
	}

	prov, _ = computeProvenance(ctx, d, task.ID, w.ID, nil)
	if prov != "unverified" {
		t.Fatalf("no evidence must yield unverified, got %q", prov)
	}
}

// TestPlaybookGating pins the settings opt-in: the playbook and
// deliver_solution tools appear only when the playbook setting is on.
func TestPlaybookGating(t *testing.T) {
	hasNamed := func(tools []tool.CoreTool, name string) bool {
		for _, tl := range tools {
			if tl.Name() == name {
				return true
			}
		}
		return false
	}

	w := &Worker{TaskID: 1, Work: &db.Node{ID: 1, Title: "x"}}
	if hasNamed(w.tools(), "playbook") || hasNamed(w.tools(), "deliver_solution") {
		t.Fatal("playbook tools exposed with playbook off")
	}
	w.Playbook = true
	if !hasNamed(w.tools(), "playbook") || !hasNamed(w.tools(), "deliver_solution") {
		t.Fatal("playbook tools missing with playbook on")
	}

	p := &Planner{TaskID: 1}
	if hasNamed(p.tools(&PlannerRound{}), "playbook") {
		t.Fatal("planner playbook tool exposed with playbook off")
	}
	p.Playbook = true
	if !hasNamed(p.tools(&PlannerRound{}), "playbook") {
		t.Fatal("planner playbook tool missing with playbook on")
	}
}
