package db

import (
	"context"
	"strings"
)

// Activity is one audit-trail row: every model/tool event of every session
// (ARTEX activity learning: the audit trail AND the source of truth that
// provenance and evidence checks are verified against).
type Activity struct {
	ID        int64  `json:"id"`
	TaskID    int64  `json:"task_id"`
	NodeID    int64  `json:"node_id"` // work node for worker runs; 0 for planner
	Session   string `json:"session"`
	Role      string `json:"role"` // planner|worker
	Kind      string `json:"kind"` // tool_use|tool_result|text|thinking|result|usage
	Tool      string `json:"tool"`
	Summary   string `json:"summary"`
	Detail    string `json:"detail"`
	IsError   bool   `json:"is_error"`
	CreatedAt int64  `json:"created_at"`
}

// AddActivity appends an audit row and returns its id.
func (d *DB) AddActivity(ctx context.Context, a Activity) (int64, error) {
	res, err := d.db.ExecContext(ctx,
		`INSERT INTO activities(task_id, node_id, session, role, kind, tool, summary, detail, is_error)
		 VALUES (?,?,?,?,?,?,?,?,?)`,
		a.TaskID, a.NodeID, a.Session, a.Role, a.Kind, a.Tool, a.Summary, a.Detail, b2i(a.IsError))
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// GetActivity loads one activity row.
func (d *DB) GetActivity(ctx context.Context, id int64) (*Activity, error) {
	a := &Activity{}
	err := d.db.QueryRowContext(ctx,
		`SELECT id, task_id, node_id, session, role, kind, tool, summary, detail, is_error, created_at
		 FROM activities WHERE id=?`, id).
		Scan(&a.ID, &a.TaskID, &a.NodeID, &a.Session, &a.Role, &a.Kind, &a.Tool,
			&a.Summary, &a.Detail, &a.IsError, &a.CreatedAt)
	if err != nil {
		return nil, err
	}
	return a, nil
}

// ListToolResults returns recorded tool_result activities for one work item,
// newest first, capped. This is the corpus provenance verification checks
// evidence quotes and fact evidence lines against.
func (d *DB) ListToolResults(ctx context.Context, taskID, nodeID int64, limit int) ([]*Activity, error) {
	rows, err := d.db.QueryContext(ctx,
		`SELECT id, task_id, node_id, session, role, kind, tool, summary, detail, is_error, created_at
		 FROM activities WHERE task_id=? AND node_id=? AND kind='tool_result'
		 ORDER BY id DESC LIMIT ?`,
		taskID, nodeID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*Activity
	for rows.Next() {
		a := &Activity{}
		if err := rows.Scan(&a.ID, &a.TaskID, &a.NodeID, &a.Session, &a.Role, &a.Kind,
			&a.Tool, &a.Summary, &a.Detail, &a.IsError, &a.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// SearchActivities keyword-searches the audit trail of a task (ARTEX
// search_all_worker_traces learning: observations outlive the worker that
// made them; other work items can fish them out by keyword).
func (d *DB) SearchActivities(ctx context.Context, taskID int64, pattern string, limit int) ([]*Activity, error) {
	like := "%" + strings.ToLower(pattern) + "%"
	rows, err := d.db.QueryContext(ctx,
		`SELECT id, task_id, node_id, session, role, kind, tool, summary, detail, is_error, created_at
		 FROM activities WHERE task_id=? AND (LOWER(summary) LIKE ? OR LOWER(detail) LIKE ?)
		 ORDER BY id DESC LIMIT ?`,
		taskID, like, like, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*Activity
	for rows.Next() {
		a := &Activity{}
		if err := rows.Scan(&a.ID, &a.TaskID, &a.NodeID, &a.Session, &a.Role, &a.Kind,
			&a.Tool, &a.Summary, &a.Detail, &a.IsError, &a.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// CountToolUses counts recorded tool_use activities for a task — the
// durable task-budget meter (budgets survive restarts, ARTEX §6.6 learning).
func (d *DB) CountToolUses(ctx context.Context, taskID int64) (int, error) {
	var n int
	err := d.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM activities WHERE task_id=? AND kind='tool_use'`, taskID).Scan(&n)
	return n, err
}

// ActivitiesAfter returns activities with id > after, oldest first, capped
// (the SSE stream and the activity pager share this).
func (d *DB) ActivitiesAfter(ctx context.Context, taskID, after int64, limit int) ([]*Activity, error) {
	rows, err := d.db.QueryContext(ctx,
		`SELECT id, task_id, node_id, session, role, kind, tool, summary, detail, is_error, created_at
		 FROM activities WHERE task_id=? AND id>? ORDER BY id ASC LIMIT ?`,
		taskID, after, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*Activity
	for rows.Next() {
		a := &Activity{}
		if err := rows.Scan(&a.ID, &a.TaskID, &a.NodeID, &a.Session, &a.Role, &a.Kind,
			&a.Tool, &a.Summary, &a.Detail, &a.IsError, &a.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}
