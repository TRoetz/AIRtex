// Package db is AIRtex's durable store: the task state machine, the
// goal/work/fact/artifact graph, the claim-lease work frontier, the activity
// audit trail, evidence bindings, and planner recovery state.
package db

import (
	"database/sql"
	_ "embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync/atomic"
	"time"

	_ "modernc.org/sqlite"
)

//go:embed schema.sql
var schemaSQL string

// memSeq names unique shared-cache in-memory databases.
var memSeq int64

// DB wraps the SQLite handle. A single file is the whole system state.
type DB struct {
	db  *sql.DB
	dir string
}

// Dir is the directory holding the store file; uploaded attachments live
// beside it under attachments/. For ":memory:" stores a per-process temp
// directory is used.
func (d *DB) Dir() string { return d.dir }

// IsTerminal reports whether a task status ends the run (ARTEX
// db.IsTerminal learning: done|failed|timeout).
func IsTerminal(status string) bool {
	return status == "done" || status == "failed" || status == "timeout"
}

// Open opens (creating if needed) the store at path and applies the schema.
// WAL + busy_timeout keep the multi-goroutine engine (planner + N workers +
// sweep) safe on one file. ":memory:" becomes a uniquely-named shared-cache
// in-memory DB so every pooled connection sees the same database.
func Open(path string) (*DB, error) {
	dsn := path
	switch path {
	case ":memory:":
		dsn = fmt.Sprintf("file:airtex_mem_%d?mode=memory&cache=shared&_pragma=foreign_keys(1)",
			atomic.AddInt64(&memSeq, 1))
	default:
		dsn = path + "?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)"
	}
	sqlDB, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open store: %w", err)
	}
	// SQLite serializes writers; a small pool avoids lock churn without
	// starving the planner or a worker. Idle connections are kept so a
	// shared-cache in-memory DB is never dropped mid-test.
	sqlDB.SetMaxOpenConns(4)
	sqlDB.SetMaxIdleConns(4)
	sqlDB.SetConnMaxLifetime(time.Hour)
	if _, err := sqlDB.Exec(schemaSQL); err != nil {
		sqlDB.Close()
		return nil, fmt.Errorf("apply schema: %w", err)
	}
	dir, err := storeDir(path)
	if err != nil {
		sqlDB.Close()
		return nil, err
	}
	return &DB{db: sqlDB, dir: dir}, nil
}

// Close releases the store.
func (d *DB) Close() error { return d.db.Close() }

// Handle exposes the raw handle for tests and ad-hoc queries.
func (d *DB) Handle() *sql.DB { return d.db }

// storeDir resolves the attachment directory for a store path.
func storeDir(path string) (string, error) {
	if path == ":memory:" {
		return os.MkdirTemp("", "airtex-att")
	}
	return filepath.Dir(path), nil
}

func nowMs() int64 { return time.Now().UnixMilli() }

var (
	// ErrNotFound is returned when a row lookup misses.
	ErrNotFound = errors.New("not found")
	// ErrClaimLost mirrors ARTEX db.ErrIntentClaimLost: the claim token no
	// longer matches (expired and swept, or rolled back) — the run's writes
	// are void.
	ErrClaimLost = errors.New("claim lost")
)
