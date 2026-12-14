package db

import (
	"context"
	"database/sql"
	"errors"
)

// Node kinds and states (schema CHECK mirrors these).
const (
	KindGoal     = "goal"
	KindWork     = "work"
	KindFact     = "fact"
	KindArtifact = "artifact"
)

// Node is one graph row: a goal, a claimable work item, a fact, or an
// artifact. Work items carry the claim-lease columns.
type Node struct {
	ID             int64  `json:"id"`
	TaskID         int64  `json:"task_id"`
	Kind           string `json:"kind"`
	State          string `json:"state"`
	Title          string `json:"title"`
	Body           string `json:"body"`
	Priority       int    `json:"priority"`
	GoalID         int64  `json:"goal_id"`
	Provenance     string `json:"provenance"` // fact: recorded|operator|unverified — server-computed only
	Confidence     string `json:"confidence"` // fact: observed|inferred|speculative
	Payload        string `json:"payload"`    // JSON details
	NotBefore      int64  `json:"not_before"`
	ClaimToken     string `json:"claim_token,omitempty"`
	ClaimExpiresAt int64  `json:"claim_expires_at,omitempty"`
	BlockedReason  string `json:"blocked_reason"`
	CreatedAt      int64  `json:"created_at"`
	UpdatedAt      int64  `json:"updated_at"`
}

// NodeOpts tunes AddNode.
type NodeOpts struct {
	Priority   int
	GoalID     int64
	Provenance string
	Confidence string
	Payload    string
}

// AddNode inserts a graph node. State starts at the kind's initial value:
// goal/work 'open', fact/artifact 'confirmed'.
func (d *DB) AddNode(ctx context.Context, taskID int64, kind, title, body string, opts NodeOpts) (*Node, error) {
	initial := "open"
	if kind == KindFact || kind == KindArtifact {
		initial = "confirmed"
	}
	payload := opts.Payload
	if payload == "" {
		payload = "{}"
	}
	res, err := d.db.ExecContext(ctx,
		`INSERT INTO nodes(task_id, kind, state, title, body, priority, goal_id, provenance, confidence, payload)
		 VALUES (?,?,?,?,?,?,?,?,?,?)`,
		taskID, kind, initial, title, body, opts.Priority, opts.GoalID, opts.Provenance, opts.Confidence, payload)
	if err != nil {
		return nil, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}
	return d.GetNode(ctx, id)
}

const nodeCols = `SELECT id, task_id, kind, state, title, body, priority, goal_id,
	provenance, confidence, payload, not_before, claim_token, claim_expires_at,
	blocked_reason, created_at, updated_at FROM nodes`

// GetNode loads one node.
func (d *DB) GetNode(ctx context.Context, id int64) (*Node, error) {
	n := &Node{}
	err := d.db.QueryRowContext(ctx, nodeCols+` WHERE id=?`, id).
		Scan(&n.ID, &n.TaskID, &n.Kind, &n.State, &n.Title, &n.Body, &n.Priority,
			&n.GoalID, &n.Provenance, &n.Confidence, &n.Payload, &n.NotBefore,
			&n.ClaimToken, &n.ClaimExpiresAt, &n.BlockedReason, &n.CreatedAt, &n.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return n, err
}

func (n *Node) scanFrom(s interface{ Scan(dest ...any) error }) error {
	return s.Scan(&n.ID, &n.TaskID, &n.Kind, &n.State, &n.Title, &n.Body, &n.Priority,
		&n.GoalID, &n.Provenance, &n.Confidence, &n.Payload, &n.NotBefore,
		&n.ClaimToken, &n.ClaimExpiresAt, &n.BlockedReason, &n.CreatedAt, &n.UpdatedAt)
}

// ListNodes returns nodes of the given kinds for a task, capped.
func (d *DB) ListNodes(ctx context.Context, taskID int64, kinds []string, state string, limit int) ([]*Node, error) {
	q := nodeCols + ` WHERE task_id=?`
	args := []any{taskID}
	if len(kinds) == 1 {
		q += ` AND kind=?`
		args = append(args, kinds[0])
	} else if len(kinds) > 1 {
		q += ` AND kind IN (`
		for i, k := range kinds {
			if i > 0 {
				q += ","
			}
			q += "?"
			args = append(args, k)
		}
		q += `)`
	}
	if state != "" {
		q += ` AND state=?`
		args = append(args, state)
	}
	q += ` ORDER BY id DESC LIMIT ?`
	args = append(args, limit)
	rows, err := d.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*Node
	for rows.Next() {
		n := &Node{}
		if err := n.scanFrom(rows); err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

// AddEdge records a lineage relation (spawns|derived_from|yields|proves|covers).
func (d *DB) AddEdge(ctx context.Context, taskID, src, dst int64, rel string) error {
	_, err := d.db.ExecContext(ctx,
		`INSERT OR IGNORE INTO edges(task_id, src, dst, rel) VALUES (?,?,?,?)`,
		taskID, src, dst, rel)
	return err
}

// SetNodeState moves a node to a new state (goal met/abandoned, fact
// dismissed, ...). Work-item transitions go through claims.go instead.
func (d *DB) SetNodeState(ctx context.Context, id int64, state string) error {
	_, err := d.db.ExecContext(ctx,
		`UPDATE nodes SET state=?, updated_at=? WHERE id=?`, state, nowMs(), id)
	return err
}

// SetNodeFactFields stamps server-computed provenance/confidence (the agent
// never sets these directly — provenance.go decides).
func (d *DB) SetNodeFactFields(ctx context.Context, id, provenance, confidence string) error {
	_, err := d.db.ExecContext(ctx,
		`UPDATE nodes SET provenance=?, confidence=?, updated_at=? WHERE id=?`,
		provenance, confidence, nowMs(), id)
	return err
}

// SetNotBefore parks a work item until ts (report_planning_wait).
func (d *DB) SetNotBefore(ctx context.Context, id, ts int64) error {
	_, err := d.db.ExecContext(ctx,
		`UPDATE nodes SET not_before=?, updated_at=? WHERE id=? AND kind='work' AND state='open'`,
		ts, nowMs(), id)
	return err
}

// SetBlockedReason records why a work item is blocked/exhausted.
func (d *DB) SetBlockedReason(ctx context.Context, id int64, reason string) error {
	_, err := d.db.ExecContext(ctx,
		`UPDATE nodes SET blocked_reason=?, updated_at=? WHERE id=?`, reason, nowMs(), id)
	return err
}

// HasOpenGoal reports whether any goal node is still open.
func (d *DB) HasOpenGoal(ctx context.Context, taskID int64) (bool, error) {
	var n int
	err := d.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM nodes WHERE task_id=? AND kind='goal' AND state='open'`,
		taskID).Scan(&n)
	return n > 0, err
}

// CountGoals returns (open, met, abandoned) goal counts.
func (d *DB) CountGoals(ctx context.Context, taskID int64) (open, met, abandoned int, err error) {
	rows, err := d.db.QueryContext(ctx,
		`SELECT state, COUNT(*) FROM nodes WHERE task_id=? AND kind='goal' GROUP BY state`, taskID)
	if err != nil {
		return 0, 0, 0, err
	}
	defer rows.Close()
	for rows.Next() {
		var st string
		var c int
		if err := rows.Scan(&st, &c); err != nil {
			return 0, 0, 0, err
		}
		switch st {
		case "open":
			open = c
		case "met":
			met = c
		case "abandoned":
			abandoned = c
		}
	}
	return open, met, abandoned, rows.Err()
}

// Overview is the planner's situation snapshot (ARTEX graphOverviewDataFor
// learning: the planner reads a compressed world, not the raw tables).
type Overview struct {
	Goals        []*Node // all goals with state
	OpenWork     []*Node // top-N open work by priority DESC, id ASC
	RunningWork  []*Node // currently running work
	RecentFacts  []*Node // newest facts
	Artifacts    []*Node // newest artifacts
	WorkCounts   map[string]int
	FrontierOpen int // total open work (OpenWork is capped)
}

// OverviewCap bounds the open-work list handed to the planner (ARTEX
// openIntentsCap=30 learning).
const OverviewCap = 30

// Overview builds the planner snapshot.
func (d *DB) Overview(ctx context.Context, taskID int64) (*Overview, error) {
	o := &Overview{WorkCounts: map[string]int{}}
	var err error
	if o.Goals, err = d.ListNodes(ctx, taskID, []string{KindGoal}, "", 50); err != nil {
		return nil, err
	}
	if o.OpenWork, err = d.Frontier(ctx, taskID, OverviewCap); err != nil {
		return nil, err
	}
	if o.RunningWork, err = d.ListNodes(ctx, taskID, []string{KindWork}, "running", 20); err != nil {
		return nil, err
	}
	if o.RecentFacts, err = d.ListNodes(ctx, taskID, []string{KindFact}, "confirmed", 20); err != nil {
		return nil, err
	}
	if o.Artifacts, err = d.ListNodes(ctx, taskID, []string{KindArtifact}, "confirmed", 20); err != nil {
		return nil, err
	}
	rows, err := d.db.QueryContext(ctx,
		`SELECT state, COUNT(*) FROM nodes WHERE task_id=? AND kind='work' GROUP BY state`, taskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var st string
		var c int
		if err := rows.Scan(&st, &c); err != nil {
			return nil, err
		}
		o.WorkCounts[st] = c
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	var total int
	if err := d.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM nodes WHERE task_id=? AND kind='work' AND state='open'`,
		taskID).Scan(&total); err != nil {
		return nil, err
	}
	o.FrontierOpen = total
	return o, nil
}
