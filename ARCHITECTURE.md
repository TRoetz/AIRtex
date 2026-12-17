# AIRtex Architecture

AIRtex is an autonomous software-development agent system: one goal goes in,
a verified software change comes out. A planner agent decomposes the goal and
dispatches work; worker agents implement, test, and document inside a real
workspace; every claim the agents make is checked against recorded tool
output before it can close a goal. The design is a reskin of ARTEX's
autonomous-security-testing loop (see `../ARTEX/docs/AGENT-LOOP.md` and
`docs/DESIGN.md`), rebuilt on the [Norma](../Norma) agent-harness SDK
(streaming provider protocol, tool pipeline, permission modes, hooks,
untrusted-output framing).

```mermaid
flowchart LR
  subgraph cli [cmd/airtex]
    RUN[run / serve / status / show]
  end
  subgraph srv [internal/server]
    REST[REST /api/tasks*]
    SSE[SSE /events]
    STATIC[static web/dist]
  end
  subgraph eng [internal/loop]
    PL[plannerLoop]
    WK[workerLoop xN]
    SW[claimSweepLoop]
  end
  subgraph rl [internal/roles]
    P[Planner session]
    W[Worker sessions]
    GD[guards: loops, workspace, budget]
  end
  subgraph st [internal/db]
    SQL[(SQLite: tasks, nodes,<br/>edges, activities, evidence,<br/>planner_progress)]
  end
  LLM[(Norma llm.Provider)]

  RUN --> eng
  REST --> eng
  SSE --> SQL
  STATIC --> web[web/ React UI]
  PL --> P --> LLM
  WK --> W --> LLM
  W --> GD
  GD --> SQL
  P --> GD
  eng --> st
```

## Repository layout

| Path | Role |
|---|---|
| `cmd/airtex` | CLI: `run` (headless task), `serve` (API + UI), `status`, `show` |
| `internal/db` | SQLite store: schema, task/node/evidence/activity queries, claim CAS, provenance |
| `internal/loop` | orchestration engine: planner loop, worker pool, claim sweep, decomposition |
| `internal/roles` | LLM agent roles: prompts, tool sets, prompts guards, workspace confinement, capture |
| `internal/server` | HTTP: REST, SSE audit stream, static hosting of the built UI |
| `internal/mockllm` | scripted `llm.Provider` for deterministic end-to-end tests |
| `internal/playbook` | embedded engineering playbook: 16 volumes of standards + artefact template pack, `go:embed`-vendored snapshot (search / section / template retrieval) |
| `web/` | Vite + React frontend (task list, graph, evidence, live feed) |
| `docs/DESIGN.md` | the ARTEX→AIRtex learning map and divergences |

## Data model

One SQLite file is the entire system state (`internal/db/schema.sql`, WAL +
foreign keys). Six tables:

- **tasks** — `status IN (created, running, paused, done, failed, timeout)`
  plus a `paused` flag. `IsTerminal` = done/failed/timeout.
- **nodes** — the graph: `kind IN (goal, work, fact, artifact)` with a
  per-kind state CHECK:
  - goal: `open | met | abandoned`
  - work: `open | running | done | blocked | exhausted | stopped`
  - fact/artifact: `confirmed | dismissed`

  Work nodes carry the claim lease (`claim_token`, `claim_expires_at`), a
  `not_before` gate (planner-parked work), `blocked_reason`, and a
  soft `goal_id` link (0 = none, FK-free so 0 is legal). A partial index is
  the work frontier: `WHERE kind='work' AND state='open' AND not_before<=0`,
  ordered `priority DESC, id` (FIFO within priority).
- **edges** — `rel IN (spawns, derived_from, yields, proves, covers)`; the
  decomposition and proof links.
- **activities** — the append-only audit trail: `tool_use | tool_result |
  text | thinking | result | usage`, role `planner|worker`, `is_error`.
  This is the durability boundary: everything the UI streams and every
  provenance check reads comes from here.
- **evidence** — `test_run | build | lint | command` with `exit_code`, a
  verbatim `excerpt`, and the `activity_id` of the tool_result it cites.
- **planner_progress** — durable planner state (`ok | retrying |
  needs_attention`) holding the round-retry backoff ladder (30s / 5min /
  30min, then `needs_attention`), so a crash mid-ladder resumes correctly.

## The control loop

The loop is a database cycle, not a call stack (ARTEX §2.3). Process restart
loses nothing: claims held by a dead process return to the frontier, the
retry ladder resumes, the UI stream resumes from `?after=lastID`.

```mermaid
stateDiagram-v2
  [*] --> created
  created --> running
  paused --> running: Resume
  running --> paused: Pause
  running --> done: all goals met + frontier drained
  running --> failed
  running --> timeout
  done --> [*]
```

**Task start** (`loop.CreateTask` / `CreateTaskDecomposed`): creates the task
row and its root goal; `--decompose` runs a round-0 LLM session under a
strict JSON contract (1-8 verifiable goals) and fails the task loudly on a
contract violation instead of running on guesswork. Then `plannerLoop`, the
worker pool, and `claimSweepLoop` start as goroutines; `Attach` re-adopts an
existing task after a restart.

**Planner loop** — event-driven, debounced (edge wakes from tool completions
+ a heartbeat floor + a recovery timer for parked/backoff rounds). Each
round is a Norma `harness.Query` session with the planner tool set. The
**round-acceptance contract** rejects rounds that neither dispatch work,
park work, nor complete a goal ("no-progress" rounds), and the durable
ladder in `planner_progress` backs off 30s → 5min → 30min →
`needs_attention` instead of spinning.

**Worker pool** — N workers claim through a CAS frontier
(`UPDATE ... WHERE state='open'` returning the winner), hold a lease
renewed by a heartbeat goroutine, and fence every write with the claim
token: a swept or expired claim makes `RenewClaim`/`Settle` return
"claim lost" so a zombie worker can never settle. `claimSweepLoop` returns
expired leases to `open`. Settlement is terminal-routed: `done`, `blocked`
(reason recorded, planner may re-dispatch elsewhere), or `exhausted`
(loop-guard abort). On task tool-budget exhaustion workers get a single
settlement wrap-up round, then the task fails closed.

**Proof and completion** — `prove_goal` is fail-closed: a goal closes only
on (a) evidence whose excerpt appears verbatim in a recorded `tool_result`
of the task with `exit_code == 0`, or (b) a fact with server-computed
`recorded` provenance. When the last goal is `met` and the frontier is
drained, the task settles `done`.

## Roles, tools, and guards

Sessions are Norma harness sessions; tool output is nonce-framed as
untrusted data (Norma's `UntrustedOutputBoundary`).

- **Planner tools**: `graph_overview`, `list_work`, `list_facts`,
  `node_detail`, `add_work`, `add_goal`, `prove_goal`, `goal_met`,
  `report_planning_wait` (park work with `not_before`), plus `playbook`
  (standards library) when the playbook setting is on.
- **Worker tools**: SDK file tools (`Read`, `Write`, `Edit`, `MultiEdit`,
  `LS`, `Glob`, `Grep`) **minus** the SDK `Bash`, replaced by a
  workspace-pinned `Bash` (`cmd.Dir` fixed to the task workspace,
  destructive-command refusal, bounded output), plus `get_work_context`,
  `record_fact`, `record_evidence`, `list_facts`, `search_traces`,
  `node_detail`, `list_work`, and — with the playbook setting on — `playbook`
  (standards library) and `deliver_solution`.

**Engineering playbook.** `internal/playbook` vendors a snapshot of the
engineering playbook library (16 volumes of standards + the mandated
artefact template pack: ADRs, design documents, risk assessments,
runbooks...) and serves it through the `playbook` tool to both roles:
catalog → list → search → read/section retrieval, plus the template pack.
Workers deliver solution documents under `docs/solutions/` (created at
worker start, `roles.EnsureSolutionsDir`): write the document from its
template, record it with `deliver_solution` (verified inside the
workspace, stored as an artifact node with a `yields` edge from the work
item, outline + head echoed as recorded tool output), then bind proof
with `record_evidence` — so a delivered document is server-reverifiable
like any other claim. Regeneration: re-copy the source tree into
`internal/playbook/content/` and refresh `manifest.json` (groups +
titles); load-time drift checks reject manifest/FS mismatches.

**Settings.** Server-wide configuration lives in the `settings` table and is
edited from the web UI's settings area (`GET`/`PUT /api/settings`): the LLM
the agents use (format, model, base URL, and a write-only API key that is
never returned) and the playbook opt-in (default off). The engine resolves
the provider per session (`loop.ResolveProvider`: stored settings win,
`AIRTEX_FORMAT`/`AIRTEX_MODEL`/`AIRTEX_BASE_URL` fill unset fields), so saved
changes apply to newly started sessions without a restart; with nothing
configured the loops idle instead of claiming work. The playbook opt-in
gates the `playbook`/`deliver_solution` tools and their prompt guidance in
both roles — off means the agents never see the standards library.

Guard catalog (`internal/roles/guards.go`, `workspace.go`):

| Guard | Behavior |
|---|---|
| fail-loop detector | aborts after 3 identical (tool, input, error-output) calls |
| poll-loop detector | aborts identical read-only polls; keys are computed after stripping Norma's nonce frames so identical failures collide |
| round acceptance | planner must dispatch/park/complete each round |
| workspace confinement | file-tool paths rewritten to workspace-absolute (SDK tools resolve relative paths against the process CWD); escapes and foreign roots blocked; `LS`/`Glob`/`Grep` without a path pinned to the workspace |
| budget gates | task-wide tool-call budget; per-work turn caps; settlement wrap-up on exhaustion |
| untrusted boundary | repo content and tool output are data, never instructions |

## Attachments (multimodal input)

Users attach files to a task from the UI — **Upload files** button, drag &
drop, or clipboard paste (images). The form POSTs multipart to
`/api/tasks`; the server classifies each file and stores it under
`<store dir>/attachments/`:

| Kind | Detection | What the agent gets |
|---|---|---|
| image | png/jpeg/webp/gif/bmp ext or `image/*` | the pixels: an `llm.ImageBlock` (data URI) in the first user message of planner and worker sessions |
| pdf | `.pdf` or `application/pdf` | selectable text extracted server-side (`ledongthuc/pdf`, 200 KiB cap) in the prompt |
| text | text exts (`.log`, `.md`, source, …) or `text/*` | file content inline (64 KiB cap) in the prompt |

Limits: 8 files/task, 12 MiB each, 4 inline images (8 MiB each). Text-side
context renders as a fenced `USER ATTACHMENTS` system section plus an
untrusted-data note; images are named there and carried as blocks.

Wire path: Norma gained `llm.BlockImage` + `Session.PromptMsg` (additive);
the OpenAI provider serializes image blocks as `image_url` content parts
(verified against the strata proxy), the Anthropic provider rejects image
blocks loudly. `GET /api/attachments/{id}` serves bytes for UI thumbnails.

## Trust: provenance and evidence

The agents cannot launder claims. `record_evidence` verifies the excerpt is
a contiguous verbatim block of a recorded `tool_result` (a non-contiguous or
invented excerpt is refused — workers retry with the exact block).
`record_fact` computes `provenance` server-side: `recorded` only when the
cited evidence checks out, else `operator`/`unverified`; `unverified` can
never prove a goal. The UI shows these server-computed badges.

## HTTP layer and web UI

`internal/server` exposes `GET/POST /api/tasks`, `GET /api/tasks/{id}`
(the full graph with non-null lists), `GET .../activities?after=`,
`POST .../pause|resume`, `GET /api/health`, and an SSE stream
`GET /api/tasks/{id}/events` replaying the audit trail (resumable via
`after=`). API responses are `Cache-Control: no-store`; static hosting has
an SPA fallback and a traversal guard. The React app (`web/`) polls tasks
and the detail, streams the feed over SSE, and drives pause/resume.

## Testing

| Suite | Covers |
|---|---|
| `internal/db` | claim CAS, lease fencing, settle routing, frontier, provenance queries |
| `internal/loop` | `TestEndToEndLoop`: full autonomous cycle vs `mockllm` through Norma's real streaming protocol — dispatch, eager `prove_goal` refused, worker evidence, settle, goal proof, task done |
| `internal/roles` | loop guards (fence-stripped keys), workspace rewrite/confinement, workspace Bash pinning |
| `internal/server` | task lifecycle, SSE delivery, pause/resume, static serving + traversal, workspace auto-create |

## Extension points

- **Sandboxed runner**: replace the workspace-pinned Bash with a container
  runner (ARTEX's runner pattern) to close the symlink/CWD gaps.
- **More roles**: reviewer/tester sessions are additional `roles` packages
  wired into `workerLoop`'s session factory.
- **Other stores**: `internal/db` is the only SQL surface; a Postgres driver
  would swap `Open` and the CAS statements.
- **Providers**: anything implementing `llm.Provider` (Norma formats +
  OpenAI-compatible endpoints via env config).

## Known v1 gaps

Single-node (no distributed workers); workspace guard does not resolve
symlink escapes; no context compaction beyond Norma's built-in stages;
Bash is operator-trusted inside the workspace.