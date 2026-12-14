package db

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// Planner recovery ladder (ARTEX db/planner_progress.go learning): a
// planning round that cannot make progress retries durably — 30s / 5min /
// 30min — and parks at 'needs_attention' after MaxPlanningFailures. The
// state lives in the DB, so a restart resumes the same backoff.
var planningRetryBackoff = [MaxPlanningFailures]time.Duration{
	30 * time.Second,
	5 * time.Minute,
	30 * time.Minute,
}

// MaxPlanningFailures caps the retry ladder before parking.
const MaxPlanningFailures = 3

// PlanningState is the persisted planner recovery state.
type PlanningState struct {
	State     string // ok|retrying|needs_attention
	Failures  int
	NextCheck int64 // unix ms; 0 = no timer
}

// PlanningStateFor loads the recovery state (missing row = ok).
func (d *DB) PlanningStateFor(ctx context.Context, taskID int64) (*PlanningState, error) {
	ps := &PlanningState{State: "ok"}
	err := d.db.QueryRowContext(ctx,
		`SELECT state, failures, next_check_at FROM planner_progress WHERE task_id=?`,
		taskID).Scan(&ps.State, &ps.Failures, &ps.NextCheck)
	if err != nil {
		// No row yet: treat as ok. (sql.ErrNoRows is the only miss here.)
		if isNoRows(err) {
			return ps, nil
		}
		return nil, err
	}
	return ps, nil
}

// PlanningAllowed gates a planning round on the recovery state: 'ok' always
// allows; 'retrying' allows only past next_check_at; 'needs_attention'
// allows nothing (a human must look).
func (d *DB) PlanningAllowed(ctx context.Context, taskID int64, now time.Time) (bool, error) {
	ps, err := d.PlanningStateFor(ctx, taskID)
	if err != nil {
		return false, err
	}
	switch ps.State {
	case "ok":
		return true, nil
	case "retrying":
		return ps.NextCheck <= now.UnixMilli(), nil
	default: // needs_attention
		return false, nil
	}
}

// RecordPlanningFailure advances the ladder after a failed round. It returns
// the next-check delay the engine should arm its recovery timer with.
func (d *DB) RecordPlanningFailure(ctx context.Context, taskID int64, now time.Time) (time.Duration, error) {
	ps, err := d.PlanningStateFor(ctx, taskID)
	if err != nil {
		return 0, err
	}
	failures := ps.Failures + 1
	if failures >= MaxPlanningFailures {
		_, err := d.db.ExecContext(ctx,
			`INSERT INTO planner_progress(task_id, state, failures, next_check_at, updated_at)
			 VALUES (?, 'needs_attention', ?, 0, strftime('%s','now')*1000)
			 ON CONFLICT(task_id) DO UPDATE SET state='needs_attention', failures=excluded.failures,
			   next_check_at=0, updated_at=excluded.updated_at`,
			taskID, failures)
		return 0, err
	}
	delay := planningRetryBackoff[failures-1]
	next := now.Add(delay).UnixMilli()
	_, err = d.db.ExecContext(ctx,
		`INSERT INTO planner_progress(task_id, state, failures, next_check_at, updated_at)
		 VALUES (?, 'retrying', ?, ?, strftime('%s','now')*1000)
		 ON CONFLICT(task_id) DO UPDATE SET state='retrying', failures=excluded.failures,
		   next_check_at=excluded.next_check_at, updated_at=excluded.updated_at`,
		taskID, failures, next)
	return delay, err
}

// ClearPlanningFailure resets the ladder after a successful round.
func (d *DB) ClearPlanningFailure(ctx context.Context, taskID int64) error {
	_, err := d.db.ExecContext(ctx,
		`INSERT INTO planner_progress(task_id, state, failures, next_check_at, updated_at)
		 VALUES (?, 'ok', 0, 0, strftime('%s','now')*1000)
		 ON CONFLICT(task_id) DO UPDATE SET state='ok', failures=0, next_check_at=0,
		   updated_at=excluded.updated_at`,
		taskID)
	return err
}

func isNoRows(err error) bool { return errors.Is(err, sql.ErrNoRows) }
