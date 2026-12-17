// Package loop is AIRtex's orchestration engine: the per-task state
// machine, the debounced event-driven planner loop, and the worker pool with
// a claim/lease frontier. Every pattern here is ported from ARTEX's agentic
// loop (docs/AGENT-LOOP.md §3-§5): durable state, event wakes with typed
// triggers, crash-safe claims, terminal routing, and anti-runaway guards.
package loop

import (
	"context"
	"encoding/base64"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/Autumn-27/norma/llm"

	"github.com/BaaRai/airtex/internal/db"
	"github.com/BaaRai/airtex/internal/roles"
)

// Options tunes the engine.
type Options struct {
	// Workers is the concurrent worker count (ARTEX default 3).
	Workers int
	// Debounce coalesces wake bursts (ARTEX 800ms; shorter here — dev loops
	// are quicker than security scans).
	Debounce time.Duration
	// Heartbeat is the planner's periodic supervision floor (ARTEX 600s).
	Heartbeat time.Duration
	// PlannerMaxTurns caps one planning session.
	PlannerMaxTurns int
	// WorkMaxTurns caps one work-item session (0 = unlimited).
	WorkMaxTurns int
	// TaskMaxTurns is the task-wide tool-call budget (0 = unlimited).
	TaskMaxTurns int
	// WorkMaxDuration caps one work-item run's wall clock (0 = unlimited).
	WorkMaxDuration time.Duration
}

func (o *Options) applyDefaults() {
	if o.Workers <= 0 {
		o.Workers = 3
	}
	if o.Debounce <= 0 {
		o.Debounce = 500 * time.Millisecond
	}
	if o.Heartbeat <= 0 {
		o.Heartbeat = 120 * time.Second
	}
	if o.PlannerMaxTurns <= 0 {
		o.PlannerMaxTurns = 12
	}
	if o.WorkMaxTurns <= 0 {
		o.WorkMaxTurns = 40
	}
}

// Engine runs all tasks against one store and one provider resolver.
type Engine struct {
	d *db.DB
	// resolveProvider builds the session LLM from stored settings (env
	// fallback); nil means store-only usage (no LLM at all).
	resolveProvider func(context.Context) (llm.Provider, error)
	opts            Options

	tasks      sync.Map // int64 -> *Task
	runCancels sync.Map // int64 -> context.CancelFunc (per-task loop group)
	attCache   sync.Map // int64 -> []roles.AttachmentCtx (uploads happen at creation)
	wg         sync.WaitGroup

	// OnActivity, when set, receives every audit row (CLI progress output).
	OnActivity func(db.Activity)
}

// New builds an engine. resolve may be nil for store-only usage (status
// listing); running tasks require one. The resolver is consulted per session,
// so settings changes apply to newly started sessions.
func New(d *db.DB, resolve func(context.Context) (llm.Provider, error), opts Options) *Engine {
	opts.applyDefaults()
	return &Engine{d: d, resolveProvider: resolve, opts: opts}
}

// providerFor resolves the LLM for one session: (nil, nil) when no provider
// is configured — the loops idle in that case (ARTEX §3.4).
func (e *Engine) providerFor(ctx context.Context) (llm.Provider, error) {
	if e.resolveProvider == nil {
		return nil, nil
	}
	return e.resolveProvider(ctx)
}

// playbookOn reads the opt-in playbook setting for a new session.
func (e *Engine) playbookOn(ctx context.Context) bool {
	on, err := e.d.PlaybookEnabled(ctx)
	if err != nil {
		log.Printf("[airtex] settings: playbook read failed: %v", err)
		return false
	}
	return on
}

// CreateTask inserts the task + its first goal and starts the engine for it.
func (e *Engine) CreateTask(ctx context.Context, description, goal, repo string) (*Task, error) {
	row, err := e.d.CreateTask(ctx, description, goal, db.TaskOpts{
		Repo:         repo,
		MaxTurns:     e.opts.TaskMaxTurns,
		MaxWorkTurns: e.opts.WorkMaxTurns,
	})
	if err != nil {
		return nil, err
	}
	if _, err := e.d.AddNode(ctx, row.ID, db.KindGoal, goal, goal, db.NodeOpts{}); err != nil {
		return nil, err
	}
	t := newTask(e, row.ID)
	if _, loaded := e.tasks.LoadOrStore(row.ID, t); loaded {
		return t, nil
	}
	if err := e.startTask(ctx, t); err != nil {
		return nil, err
	}
	return t, nil
}

// startTask is the idempotent engine start (ARTEX Engine.Run learning):
// reset leftover claims, mark running, spawn the loops, and kick the planner
// only if nothing is already runnable.
func (e *Engine) startTask(ctx context.Context, t *Task) error {
	// Restart recovery: claims held by a dead process return to the frontier
	// (ARTEX restoreTaskRuntimes learning).
	if _, err := e.d.ResetRunningWork(ctx, t.id); err != nil {
		return err
	}
	if err := e.d.SetTaskStatus(ctx, t.id, "running"); err != nil {
		return err
	}
	runCtx, cancel := context.WithCancel(context.Background())
	if prev, loaded := e.runCancels.LoadOrStore(t.id, cancel); loaded {
		prev.(context.CancelFunc)() // replacing a stale loop group
	}

	e.wg.Add(1)
	go func() { defer e.wg.Done(); e.plannerLoop(runCtx, t) }()
	e.wg.Add(1)
	go func() { defer e.wg.Done(); e.claimSweepLoop(runCtx, t) }()
	for i := range e.opts.Workers {
		name := fmt.Sprintf("work#%d", i+1)
		e.wg.Add(1)
		go func(name string) { defer e.wg.Done(); e.workerLoop(runCtx, t, name) }(name)
	}

	// First kick only when nothing is runnable (ARTEX §3.4).
	if runnable, err := e.d.HasRunnableWork(ctx, t.id); err == nil && !runnable {
		t.Notify()
	}
	return nil
}

// Attach reloads an existing task into the engine (restart path).
func (e *Engine) Attach(ctx context.Context, id int64) (*Task, error) {
	if _, err := e.d.GetTask(ctx, id); err != nil {
		return nil, err
	}
	t := newTask(e, id)
	if existing, loaded := e.tasks.LoadOrStore(id, t); loaded {
		return existing.(*Task), nil
	}
	if err := e.startTask(ctx, t); err != nil {
		return nil, err
	}
	return t, nil
}

// Pause stops planning and claiming for a task (running work finishes;
// ARTEX pause semantics).
func (e *Engine) Pause(ctx context.Context, id int64) error {
	if err := e.d.Pause(ctx, id, true); err != nil {
		return err
	}
	if v, ok := e.tasks.Load(id); ok {
		v.(*Task).Notify()
	}
	return nil
}

// Resume un-pauses and wakes the planner.
func (e *Engine) Resume(ctx context.Context, id int64) error {
	if err := e.d.Pause(ctx, id, false); err != nil {
		return err
	}
	if v, ok := e.tasks.Load(id); ok {
		v.(*Task).Notify()
	}
	return nil
}

// StopAll cancels every task's loop group and waits for the goroutines.
func (e *Engine) StopAll() {
	e.runCancels.Range(func(_, v any) bool {
		v.(context.CancelFunc)()
		return true
	})
	e.wg.Wait()
}

// taskRow loads the fresh DB row for guards (status can change under us).
func (e *Engine) taskRow(ctx context.Context, id int64) (*db.Task, error) {
	return e.d.GetTask(ctx, id)
}

var _ = time.Second

// CreateTaskDecomposed runs the round-0 goal decomposition (ARTEX §3.3):
// the goal text is structured into 1-8 goal nodes under a strict contract;
// a contract violation fails the task loudly instead of running on
// guesswork.
func (e *Engine) CreateTaskDecomposed(ctx context.Context, description, goal, repo string) (*Task, error) {
	row, err := e.d.CreateTask(ctx, description, goal, db.TaskOpts{
		Repo:         repo,
		MaxTurns:     e.opts.TaskMaxTurns,
		MaxWorkTurns: e.opts.WorkMaxTurns,
	})
	if err != nil {
		return nil, err
	}
	provider, err := e.providerFor(ctx)
	if err != nil {
		e.d.SetTaskStatusGuarded(ctx, row.ID, "failed")
		return nil, err
	}
	if provider == nil {
		e.d.SetTaskStatusGuarded(ctx, row.ID, "failed")
		return nil, fmt.Errorf("no LLM provider configured (settings or environment)")
	}
	specs, err := DecomposeGoals(ctx, provider, "", goal)
	if err != nil {
		e.d.SetTaskStatusGuarded(ctx, row.ID, "failed")
		return nil, err
	}
	for _, g := range specs {
		body := g.Body
		if body == "" {
			body = g.Title
		}
		if _, err := e.d.AddNode(ctx, row.ID, db.KindGoal, g.Title, body, db.NodeOpts{}); err != nil {
			e.d.SetTaskStatusGuarded(ctx, row.ID, "failed")
			return nil, err
		}
	}
	t := newTask(e, row.ID)
	if _, loaded := e.tasks.LoadOrStore(row.ID, t); loaded {
		return t, nil
	}
	if err := e.startTask(ctx, t); err != nil {
		return nil, err
	}
	return t, nil
}

// maxInlineImage caps a single image's byte size for in-message injection;
// larger images still attach (the agent sees the name) but ride only as
// extracted-free references.
const maxInlineImage = 8 << 20

var imageMIMEs = map[string]string{
	".png": "image/png", ".jpg": "image/jpeg", ".jpeg": "image/jpeg",
	".webp": "image/webp", ".gif": "image/gif", ".bmp": "image/bmp",
}

// attachments loads a task's attachments as role context: images become
// data URIs for image blocks, pdf/text kinds keep their extracted text.
// Cached per task — uploads only happen at task creation.
func (e *Engine) attachments(ctx context.Context, taskID int64) []roles.AttachmentCtx {
	if v, ok := e.attCache.Load(taskID); ok {
		atts, _ := v.([]roles.AttachmentCtx)
		return atts
	}
	rows, err := e.d.ListAttachments(ctx, taskID)
	if err != nil || len(rows) == 0 {
		return nil
	}
	out := make([]roles.AttachmentCtx, 0, len(rows))
	for _, a := range rows {
		ac := roles.AttachmentCtx{Name: a.Name, Kind: a.Kind, MIME: a.MIME, Text: a.Extracted}
		if a.Kind == "image" {
			if data, err := os.ReadFile(filepath.Join(e.d.Dir(), filepath.FromSlash(a.Path))); err == nil && len(data) <= maxInlineImage {
				ac.ImageURI = "data:" + imageMIMEOf(a.Name, a.MIME) + ";base64," + base64.StdEncoding.EncodeToString(data)
			}
		}
		out = append(out, ac)
	}
	e.attCache.Store(taskID, out)
	return out
}

func imageMIMEOf(name, mime string) string {
	if mime != "" && strings.HasPrefix(mime, "image/") {
		return mime
	}
	if m, ok := imageMIMEs[strings.ToLower(filepath.Ext(name))]; ok {
		return m
	}
	return "image/png"
}
