package db

import (
	"context"
	"database/sql"
	"errors"
)

// Task is one autonomous development run.
type Task struct {
	ID           int64
	Description  string
	Goal         string // original goal text
	Repo         string // workspace root the agent may touch
	Status       string // created|running|paused|done|failed|timeout
	Paused       bool
	MaxTurns     int // task-wide turn budget; 0 = unlimited
	MaxWorkTurns int // per-work-item turn cap; 0 = unlimited
	CreatedAt    int64
	UpdatedAt    int64
	SettledAt    int64
}

// TaskOpts tunes creation.
type TaskOpts struct {
	Repo         string
	MaxTurns     int
	MaxWorkTurns int
}

// CreateTask inserts a task row (status 'created').
func (d *DB) CreateTask(ctx context.Context, description, goal string, opts TaskOpts) (*Task, error) {
	res, err := d.db.ExecContext(ctx,
		`INSERT INTO tasks(description, goal, repo, max_turns, max_work_turns) VALUES (?,?,?,?,?)`,
		description, goal, opts.Repo, opts.MaxTurns, opts.MaxWorkTurns)
	if err != nil {
		return nil, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}
	return d.GetTask(ctx, id)
}

// GetTask loads one task.
func (d *DB) GetTask(ctx context.Context, id int64) (*Task, error) {
	t := &Task{}
	err := d.db.QueryRowContext(ctx,
		`SELECT id, description, goal, repo, status, paused, max_turns, max_work_turns, created_at, updated_at, settled_at
		 FROM tasks WHERE id=?`, id).
		Scan(&t.ID, &t.Description, &t.Goal, &t.Repo, &t.Status, &t.Paused,
			&t.MaxTurns, &t.MaxWorkTurns, &t.CreatedAt, &t.UpdatedAt, &t.SettledAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return t, err
}

// ListTasks returns all tasks, newest first.
func (d *DB) ListTasks(ctx context.Context) ([]*Task, error) {
	rows, err := d.db.QueryContext(ctx,
		`SELECT id, description, goal, repo, status, paused, max_turns, max_work_turns, created_at, updated_at, settled_at
		 FROM tasks ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*Task
	for rows.Next() {
		t := &Task{}
		if err := rows.Scan(&t.ID, &t.Description, &t.Goal, &t.Repo, &t.Status, &t.Paused,
			&t.MaxTurns, &t.MaxWorkTurns, &t.CreatedAt, &t.UpdatedAt, &t.SettledAt); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// SetTaskStatus moves a task to a new status. Terminal writes are
// first-writer-wins (ARTEX SetTerminalStatusGuarded learning): once a task is
// terminal, no other terminal status can replace it — this resolves the
// done-vs-timeout race deterministically.
func (d *DB) SetTaskStatus(ctx context.Context, id int64, status string) error {
	_, err := d.SetTaskStatusGuarded(ctx, id, status)
	return err
}

// SetTaskStatusGuarded is the CAS: the write lands only if the task is not
// already terminal. It reports whether this caller won.
func (d *DB) SetTaskStatusGuarded(ctx context.Context, id int64, status string) (bool, error) {
	if IsTerminal(status) {
		res, err := d.db.ExecContext(ctx,
			`UPDATE tasks SET status=?, settled_at=?, updated_at=?
			 WHERE id=? AND status NOT IN ('done','failed','timeout')`,
			status, nowMs(), nowMs(), id)
		if err != nil {
			return false, err
		}
		n, err := res.RowsAffected()
		return err == nil && n > 0, err
	}
	_, err := d.db.ExecContext(ctx,
		`UPDATE tasks SET status=?, updated_at=? WHERE id=?`, status, nowMs(), id)
	return true, err
}

// Pause flips the paused flag (status stays; the UI derives a paused view).
func (d *DB) Pause(ctx context.Context, id int64, paused bool) error {
	_, err := d.db.ExecContext(ctx, `UPDATE tasks SET paused=?, updated_at=? WHERE id=?`,
		b2i(paused), nowMs(), id)
	return err
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}
