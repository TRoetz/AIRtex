package loop

import (
	"fmt"
	"sync"
	"time"
)

// TriggerKind names why the planner woke (ARTEX trigger-queue learning:
// typed events, so the round knows WHAT changed, not just that something
// did).
type TriggerKind string

const (
	TriggerWorkDone TriggerKind = "work_done"
	TriggerFact     TriggerKind = "fact"
	TriggerGoal     TriggerKind = "goal"
)

// TriggerEvent is one queued wake reason.
type TriggerEvent struct {
	Kind   TriggerKind
	NodeID int64
	Text   string
	At     time.Time
}

// Task is the engine's in-memory view of one DB task row: the wake channel,
// the trigger queue, and lifecycle flags. Durable state lives in the DB;
// this struct is only the signal plumbing (ARTEX §2.3).
type Task struct {
	e      *Engine
	id     int64
	notify chan struct{} // cap 1: a non-blocking edge signal

	mu       sync.Mutex
	triggers []TriggerEvent
}

func newTask(e *Engine, id int64) *Task {
	return &Task{e: e, id: id, notify: make(chan struct{}, 1)}
}

// Notify fires a non-blocking edge wake.
func (t *Task) Notify() {
	select {
	case t.notify <- struct{}{}:
	default:
	}
}

// NotifyDone queues "work item settled" and wakes the planner.
func (t *Task) NotifyDone(workID int64) {
	t.mu.Lock()
	t.triggers = append(t.triggers, TriggerEvent{
		Kind: TriggerWorkDone, NodeID: workID,
		Text: fmt.Sprintf("work #%d settled", workID), At: time.Now(),
	})
	t.mu.Unlock()
	t.Notify()
}

// NotifyFact queues "new fact recorded" and wakes the planner.
func (t *Task) NotifyFact(nodeID int64, summary string) {
	t.mu.Lock()
	t.triggers = append(t.triggers, TriggerEvent{
		Kind: TriggerFact, NodeID: nodeID,
		Text: fmt.Sprintf("new fact #%d: %s", nodeID, summary), At: time.Now(),
	})
	t.mu.Unlock()
	t.Notify()
}

// NotifyGoal queues "goal added/changed" and wakes the planner.
func (t *Task) NotifyGoal(text string) {
	t.mu.Lock()
	t.triggers = append(t.triggers, TriggerEvent{
		Kind: TriggerGoal, Text: text, At: time.Now(),
	})
	t.mu.Unlock()
	t.Notify()
}

// drainTriggers empties the queue: one round is told exactly what changed
// since the last round.
func (t *Task) drainTriggers() []TriggerEvent {
	t.mu.Lock()
	defer t.mu.Unlock()
	out := t.triggers
	t.triggers = nil
	return out
}

// ID is the task's store id.
func (t *Task) ID() int64 { return t.id }
