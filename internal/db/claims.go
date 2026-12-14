package db

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"time"
)

// Claim lease parameters (ARTEX db.IntentClaimHeartbeatInterval / TTL
// learning: heartbeat renews, TTL expires, sweep reclaims).
const (
	ClaimHeartbeatInterval = 15 * time.Second
	ClaimTTL               = 60 * time.Second
)

// Frontier returns claimable work: state 'open' whose not_before has passed,
// priority DESC then id ASC (ARTEX ReadyFrontier ordering).
func (d *DB) Frontier(ctx context.Context, taskID int64, limit int) ([]*Node, error) {
	rows, err := d.db.QueryContext(ctx, nodeCols+`
		WHERE task_id=? AND kind='work' AND state='open' AND not_before<=?
		ORDER BY priority DESC, id ASC LIMIT ?`,
		taskID, nowMs(), limit)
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

// ClaimWork atomically claims an open work item: state 'open' -> 'running'
// with a fresh unguessable claim token and a TTL deadline (ARTEX
// ClaimIntentToken CAS learning). Exactly one of N racing workers wins.
func (d *DB) ClaimWork(ctx context.Context, id int64) (token string, ok bool, err error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", false, err
	}
	token = hex.EncodeToString(b)
	res, err := d.db.ExecContext(ctx,
		`UPDATE nodes SET state='running', claim_token=?, claim_expires_at=?, updated_at=?
		 WHERE id=? AND kind='work' AND state='open'`,
		token, nowMs()+ClaimTTL.Milliseconds(), nowMs(), id)
	if err != nil {
		return "", false, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return "", false, err
	}
	return token, n == 1, nil
}

// RenewClaim extends the lease; false means the claim was lost (expired and
// swept, or rolled back) — the caller must abort its run.
func (d *DB) RenewClaim(ctx context.Context, id int64, token string) (bool, error) {
	res, err := d.db.ExecContext(ctx,
		`UPDATE nodes SET claim_expires_at=?, updated_at=?
		 WHERE id=? AND kind='work' AND state='running' AND claim_token=? AND claim_expires_at>=?`,
		nowMs()+ClaimTTL.Milliseconds(), nowMs(), id, token, nowMs())
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return err == nil && n == 1, err
}

// SettleClaim writes a terminal (or rollback) state, fenced on the claim
// token (ARTEX SettleIntentClaim learning): a stale worker whose lease
// expired cannot overwrite the new claimer's result. state must be one of
// done|blocked|exhausted|stopped|open.
func (d *DB) SettleClaim(ctx context.Context, id int64, token, state string) (bool, error) {
	switch state {
	case "done", "blocked", "exhausted", "stopped", "open":
	default:
		return false, errors.New("invalid settle state: " + state)
	}
	switch state {
	case "done", "blocked", "exhausted", "stopped":
		res, err := d.db.ExecContext(ctx,
			`UPDATE nodes SET state=?, claim_token='', claim_expires_at=0, updated_at=?
			 WHERE id=? AND kind='work' AND state='running' AND claim_token=? AND claim_expires_at>=?`,
			state, nowMs(), id, token, nowMs())
		if err != nil {
			return false, err
		}
		n, err := res.RowsAffected()
		return err == nil && n == 1, err
	default: // "open": task-pause rollback / claim-lost rollback
		res, err := d.db.ExecContext(ctx,
			`UPDATE nodes SET state='open', claim_token='', claim_expires_at=0, updated_at=?
			 WHERE id=? AND kind='work' AND state='running' AND claim_token=? AND claim_expires_at>=?`,
			nowMs(), id, token, nowMs())
		if err != nil {
			return false, err
		}
		n, err := res.RowsAffected()
		return err == nil && n == 1, err
	}
}

// SettleClaimUnclaimed is the chat/operator path: claim a paused-adjacent
// work item that no worker holds. AIRtex has no separate paused state, so
// this settles a work item held by a dead-but-un swept claim (token ”
// accepted only when expired).
func (d *DB) ResetExpiredClaims(ctx context.Context, taskID int64) (int, error) {
	res, err := d.db.ExecContext(ctx,
		`UPDATE nodes SET state='open', claim_token='', claim_expires_at=0, updated_at=?
		 WHERE task_id=? AND kind='work' AND state='running' AND claim_expires_at>0 AND claim_expires_at<?`,
		nowMs(), taskID, nowMs())
	if err != nil {
		return 0, err
	}
	n, err := res.RowsAffected()
	return int(n), err
}

// ResetRunningWork returns ALL running work of a task to 'open' — the
// startup-recovery reset (ARTEX ResetRunningIntents learning: the previous
// process died with claims in hand).
func (d *DB) ResetRunningWork(ctx context.Context, taskID int64) (int, error) {
	res, err := d.db.ExecContext(ctx,
		`UPDATE nodes SET state='open', claim_token='', claim_expires_at=0, updated_at=?
		 WHERE task_id=? AND kind='work' AND state='running'`,
		nowMs(), taskID)
	if err != nil {
		return 0, err
	}
	n, err := res.RowsAffected()
	return int(n), err
}

// ReopenWork flips one unfinished work item (blocked|exhausted|stopped) back
// to 'open' for a rerun (ARTEX ReopenIntent learning).
func (d *DB) ReopenWork(ctx context.Context, id int64) error {
	_, err := d.db.ExecContext(ctx,
		`UPDATE nodes SET state='open', blocked_reason='', updated_at=?
		 WHERE id=? AND kind='work' AND state IN ('blocked','exhausted','stopped')`,
		nowMs(), id)
	return err
}

// HasRunnableWork reports open (wait-passed) or running work — used to
// decide whether a restart needs an initial planner kick.
func (d *DB) HasRunnableWork(ctx context.Context, taskID int64) (bool, error) {
	var n int
	err := d.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM nodes WHERE task_id=? AND kind='work' AND
		 ((state='open' AND not_before<=?) OR state='running')`,
		taskID, nowMs()).Scan(&n)
	return n > 0, err
}

// HasActiveWork reports any open or running work.
func (d *DB) HasActiveWork(ctx context.Context, taskID int64) (bool, error) {
	var n int
	err := d.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM nodes WHERE task_id=? AND kind='work' AND state IN ('open','running')`,
		taskID).Scan(&n)
	return n > 0, err
}
