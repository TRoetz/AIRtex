-- AIRtex durable store schema (SQLite).
--
-- Ported from the ARTEX agentic-loop design (ARTEX docs/AGENT-LOOP.md):
-- durable graph state instead of memory, claim-lease work frontier with
-- token fencing, activity audit trail, evidence bindings, planner recovery
-- state. Domain vocabulary maps ARTEX security concepts to SDLC concepts:
-- goal -> feature requirement, work (ARTEX "intent") -> task/ticket,
-- fact -> codebase observation, artifact -> produced/changed file,
-- evidence (ARTEX "traffic evidence") -> bound test/build/lint run.

CREATE TABLE IF NOT EXISTS tasks (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    description   TEXT    NOT NULL,
    goal          TEXT    NOT NULL,
    repo          TEXT    NOT NULL DEFAULT '',
    status        TEXT    NOT NULL DEFAULT 'created'
                  CHECK (status IN ('created','running','paused','done','failed','timeout')),
    paused        INTEGER NOT NULL DEFAULT 0,
    max_turns     INTEGER NOT NULL DEFAULT 0,   -- task-wide turn budget; 0 = unlimited
    max_work_turns INTEGER NOT NULL DEFAULT 0,  -- per-work-item turn cap; 0 = unlimited
    created_at    INTEGER NOT NULL DEFAULT (strftime('%s','now')*1000),
    updated_at    INTEGER NOT NULL DEFAULT (strftime('%s','now')*1000),
    settled_at    INTEGER NOT NULL DEFAULT 0
);

-- One graph for everything: goals, work items, facts, artifacts.
-- kind='work' rows are the claimable frontier (see claims.go).
CREATE TABLE IF NOT EXISTS nodes (
    id               INTEGER PRIMARY KEY AUTOINCREMENT,
    task_id          INTEGER NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
    kind             TEXT    NOT NULL CHECK (kind IN ('goal','work','fact','artifact')),
    state            TEXT    NOT NULL,
    title            TEXT    NOT NULL,
    body             TEXT    NOT NULL DEFAULT '',
    priority         INTEGER NOT NULL DEFAULT 0,
    goal_id          INTEGER NOT NULL DEFAULT 0,  -- soft link (0 = none); FK-free so 0 is legal
    provenance       TEXT    NOT NULL DEFAULT '',  -- fact: recorded|operator|unverified (server-computed)
    confidence       TEXT    NOT NULL DEFAULT '',  -- fact: observed|inferred|speculative
    payload          TEXT    NOT NULL DEFAULT '{}',
    not_before       INTEGER NOT NULL DEFAULT 0,   -- work: earliest runnable (report_planning_wait)
    claim_token      TEXT    NOT NULL DEFAULT '',
    claim_expires_at INTEGER NOT NULL DEFAULT 0,
    blocked_reason   TEXT    NOT NULL DEFAULT '',
    created_at       INTEGER NOT NULL DEFAULT (strftime('%s','now')*1000),
    updated_at       INTEGER NOT NULL DEFAULT (strftime('%s','now')*1000),
    CONSTRAINT ck_node_state CHECK (
        (kind='goal'                   AND state IN ('open','met','abandoned')) OR
        (kind='work'                   AND state IN ('open','running','done','blocked','exhausted','stopped')) OR
        (kind IN ('fact','artifact')   AND state IN ('confirmed','dismissed'))
    )
);

-- Partial index: the work frontier, priority DESC then FIFO (ARTEX
-- idx_expnodes_frontier). Only 'open' work with no pending wait is claimable.
CREATE INDEX IF NOT EXISTS idx_nodes_frontier ON nodes(task_id, priority DESC, id)
    WHERE kind='work' AND state='open' AND not_before<=0;
CREATE INDEX IF NOT EXISTS idx_nodes_task ON nodes(task_id, kind, state);

CREATE TABLE IF NOT EXISTS edges (
    id      INTEGER PRIMARY KEY AUTOINCREMENT,
    task_id INTEGER NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
    src     INTEGER NOT NULL REFERENCES nodes(id) ON DELETE CASCADE,
    dst     INTEGER NOT NULL REFERENCES nodes(id) ON DELETE CASCADE,
    rel     TEXT    NOT NULL CHECK (rel IN ('spawns','derived_from','yields','proves','covers')),
    UNIQUE (task_id, src, dst, rel)
);

-- Audit trail: every model/tool event of every session. Doubles as the
-- source of truth that fact provenance and evidence bindings are verified
-- against (the agent cannot claim output it did not produce).
CREATE TABLE IF NOT EXISTS activities (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    task_id    INTEGER NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
    node_id    INTEGER NOT NULL DEFAULT 0,  -- work node for worker runs; 0 for planner
    session    TEXT    NOT NULL DEFAULT '',
    role       TEXT    NOT NULL DEFAULT '', -- planner|worker
    kind       TEXT    NOT NULL,            -- tool_use|tool_result|text|thinking|result|usage
    tool       TEXT    NOT NULL DEFAULT '',
    summary    TEXT    NOT NULL DEFAULT '',
    detail     TEXT    NOT NULL DEFAULT '',
    is_error   INTEGER NOT NULL DEFAULT 0,
    created_at INTEGER NOT NULL DEFAULT (strftime('%s','now')*1000)
);
CREATE INDEX IF NOT EXISTS idx_activities_task ON activities(task_id, node_id, id);

-- Evidence bindings: a test/build/lint run attached to a fact/artifact/work
-- node. excerpt must appear verbatim in the bound tool_result activity.
CREATE TABLE IF NOT EXISTS evidence (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    task_id     INTEGER NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
    node_id     INTEGER NOT NULL REFERENCES nodes(id) ON DELETE CASCADE,
    kind        TEXT    NOT NULL CHECK (kind IN ('test_run','build','lint','command')),
    command     TEXT    NOT NULL,
    exit_code   INTEGER NOT NULL,
    excerpt     TEXT    NOT NULL,
    activity_id INTEGER NOT NULL DEFAULT 0,  -- soft link to activities.id (0 = unbound); verified in code
    created_at  INTEGER NOT NULL DEFAULT (strftime('%s','now')*1000)
);
CREATE INDEX IF NOT EXISTS idx_evidence_node ON evidence(task_id, node_id);

-- Planner recovery state: durable retry ladder + recovery timer, so a
-- backoff survives process restarts (ARTEX planner_progress learning).
CREATE TABLE IF NOT EXISTS planner_progress (
    task_id       INTEGER PRIMARY KEY REFERENCES tasks(id) ON DELETE CASCADE,
    state         TEXT    NOT NULL DEFAULT 'ok' CHECK (state IN ('ok','retrying','needs_attention')),
    failures      INTEGER NOT NULL DEFAULT 0,
    next_check_at INTEGER NOT NULL DEFAULT 0,
    updated_at    INTEGER NOT NULL DEFAULT (strftime('%s','now')*1000)
);

-- User-supplied files attached to a task (screenshots, PDFs, logs). Images
-- are sent to the model as image blocks; pdf/text kinds carry extracted
-- text for injection into session prompts. path is relative to the store
-- directory's attachments/ folder.
CREATE TABLE IF NOT EXISTS attachments (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    task_id    INTEGER NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
    name       TEXT    NOT NULL,
    mime       TEXT    NOT NULL DEFAULT '',
    kind       TEXT    NOT NULL CHECK (kind IN ('image','pdf','text','other')),
    path       TEXT    NOT NULL,
    extracted  TEXT    NOT NULL DEFAULT '',
    size       INTEGER NOT NULL DEFAULT 0,
    created_at INTEGER NOT NULL DEFAULT (strftime('%s','now')*1000)
);
CREATE INDEX IF NOT EXISTS idx_attachments_task ON attachments(task_id);

-- Server-wide settings, configured from the web UI's settings area: the LLM
-- the agents use (format/model/base URL/API key) and whether the engineering
-- playbook is available to them (opt-in, default off).
CREATE TABLE IF NOT EXISTS settings (
    key   TEXT PRIMARY KEY,
    value TEXT NOT NULL
);