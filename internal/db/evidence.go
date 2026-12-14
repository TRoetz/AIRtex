package db

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

// Evidence binds a test/build/lint run to a graph node (ARTEX traffic
// evidence learning: every claim links to raw artifacts; the server, not the
// agent, decides whether the link holds).
type Evidence struct {
	ID         int64  `json:"id"`
	TaskID     int64  `json:"task_id"`
	NodeID     int64  `json:"node_id"`
	Kind       string `json:"kind"` // test_run|build|lint|command
	Command    string `json:"command"`
	ExitCode   int    `json:"exit_code"`
	Excerpt    string `json:"excerpt"`
	ActivityID int64  `json:"activity_id"`
	CreatedAt  int64  `json:"created_at"`
}

// VerifyEvidence checks an evidence binding against the audit trail: the
// excerpt must appear verbatim in the bound tool_result activity (or, when no
// activity is bound, in ANY recorded tool_result of the same task). Returns
// the verifying activity id, or an error explaining the refusal. This is the
// fail-closed core: an agent cannot bind output it did not produce.
func VerifyEvidence(ctx context.Context, d *DB, ev Evidence) (int64, error) {
	excerpt := strings.TrimSpace(ev.Excerpt)
	if excerpt == "" {
		return 0, errors.New("evidence excerpt is empty")
	}
	if ev.ActivityID != 0 {
		a, err := d.GetActivity(ctx, ev.ActivityID)
		if err != nil {
			return 0, fmt.Errorf("bound activity not found: %w", err)
		}
		if a.TaskID != ev.TaskID || a.Kind != "tool_result" {
			return 0, errors.New("bound activity is not a tool_result of this task")
		}
		if !strings.Contains(a.Detail, excerpt) {
			return 0, errors.New("excerpt does not appear verbatim in the bound tool_result")
		}
		return a.ID, nil
	}
	// Corpus: every recorded tool_result of the task. The excerpt may cite
	// output from any work item (the worker that ran the command binds it);
	// node-scoping first would only see the planner's own results.
	results, err := d.ListToolResultsAll(ctx, ev.TaskID, 500)
	if err != nil {
		return 0, err
	}
	for _, a := range results {
		if strings.Contains(a.Detail, excerpt) {
			return a.ID, nil
		}
	}
	return 0, errors.New("excerpt does not appear in any recorded tool_result of this task")
}

// ListToolResultsAll returns tool_result activities across all nodes of a
// task (provenance searches are not node-scoped when the writer did not
// record the activity id).
func (d *DB) ListToolResultsAll(ctx context.Context, taskID int64, limit int) ([]*Activity, error) {
	rows, err := d.db.QueryContext(ctx,
		`SELECT id, task_id, node_id, session, role, kind, tool, summary, detail, is_error, created_at
		 FROM activities WHERE task_id=? AND kind='tool_result' ORDER BY id DESC LIMIT ?`,
		taskID, limit)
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

// AddEvidence inserts a verified evidence row.
func (d *DB) AddEvidence(ctx context.Context, ev Evidence, activityID int64) (int64, error) {
	res, err := d.db.ExecContext(ctx,
		`INSERT INTO evidence(task_id, node_id, kind, command, exit_code, excerpt, activity_id)
		 VALUES (?,?,?,?,?,?,?)`,
		ev.TaskID, ev.NodeID, ev.Kind, ev.Command, ev.ExitCode, ev.Excerpt, activityID)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// ListEvidence returns evidence bound to a node or task (nodeID=0: whole task).
func (d *DB) ListEvidence(ctx context.Context, taskID, nodeID int64, limit int) ([]*Evidence, error) {
	q := `SELECT id, task_id, node_id, kind, command, exit_code, excerpt, activity_id, created_at
	      FROM evidence WHERE task_id=?`
	args := []any{taskID}
	if nodeID != 0 {
		q += ` AND node_id=?`
		args = append(args, nodeID)
	}
	q += ` ORDER BY id DESC LIMIT ?`
	args = append(args, limit)
	rows, err := d.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*Evidence
	for rows.Next() {
		e := &Evidence{}
		if err := rows.Scan(&e.ID, &e.TaskID, &e.NodeID, &e.Kind, &e.Command,
			&e.ExitCode, &e.Excerpt, &e.ActivityID, &e.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// HasPassingEvidence reports whether a node has at least one test_run or
// build evidence with exit code 0 — the goal-proof gate (ARTEX prove_goal
// learning: a goal closes only on server-verified evidence).
func (d *DB) HasPassingEvidence(ctx context.Context, taskID, nodeID int64) (bool, error) {
	var n int
	err := d.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM evidence WHERE task_id=? AND node_id=? AND exit_code=0
		 AND kind IN ('test_run','build')`,
		taskID, nodeID).Scan(&n)
	return n > 0, err
}
