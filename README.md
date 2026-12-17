# AIRtex — Agentic Recursive Agent Loop for Software Development

AIRtex is an autonomous software-development agent system: give it a goal
("add rate limiting to the checkout API"), and a planner agent decomposes it
into goals and work items, worker agents implement, test, and document them in
a real workspace, and the system proves each goal with server-verified
evidence before the task completes. No human in the loop unless the agent asks.

It is a direct port of the orchestration design documented in
[ARTEX's agentic-loop guide](../ARTEX/docs/AGENT-LOOP.md), reskinned from
autonomous security testing to the full SDLC (architect → design → implement →
test → document → verify), built on the
[Norma](../Norma) agent-harness SDK.

Design and internals: see [ARCHITECTURE.md](ARCHITECTURE.md); the ARTEX→AIRtex
learning map and divergences live in [docs/DESIGN.md](docs/DESIGN.md).

## Quick start

```bash
# requires Go 1.26+ and an LLM API key in the environment
export AIRTEX_FORMAT=anthropic        # or openai / openai-responses
export AIRTEX_MODEL=claude-sonnet-4-5
export ANTHROPIC_API_KEY=***      # or OPENAI_API_KEY

go build ./cmd/airtex
./airtex run --goal "add a /health endpoint with a test" --repo ./myrepo
./airtex status
./airtex show 1
```

The store is a single SQLite file (`airtex.db` by default). Interrupting a run
loses nothing: claims held by a dead process return to the frontier on restart,
and planner backoff state is durable.

The LLM can also be configured without environment variables: run
`./airtex serve --web web/dist` and open the settings area in the sidebar
(LLM format/model/base URL/API key plus a playbook opt-in for the agents).
Stored settings win over the environment; unset fields fall back to it, and
changes apply to newly started sessions without a restart.

## What runs autonomously

1. **Round 0 (optional)** — `--decompose` splits the goal into 1-8 verifiable
   goals under a strict LLM contract; a contract violation fails the task
   loudly instead of running on guesswork.
2. **Planner loop** — an event-driven LLM session (edge wakes + heartbeat +
   recovery timer, debounced) that reads the graph and dispatches work items,
   each citing the goal it serves. Every round must dispatch, park, or
   complete — no-op rounds are rejected and retried with a durable backoff
   ladder (30s / 5min / 30min, then `needs_attention`).
3. **Worker pool** — N workers claim work items through a CAS frontier with
   lease heartbeats and token fencing: a crashed worker's work returns to the
   frontier and its late writes are rejected. Workers get file tools + Bash
   confined to the workspace, and write back facts and evidence.
4. **Write-back with server-computed provenance** — a fact's `evidence` lines
   are checked verbatim against the recorded tool output of the run. Output
   the agent actually produced is `recorded`; anything else is `unverified`
   and can never prove a goal. The agent cannot launder a claim.
5. **Fail-closed proof** — `prove_goal` closes a goal only on passing
   evidence (a test/build run with exit 0 bound to recorded output) or a
   recorded-provenance fact. When the last goal is proven and the frontier is
   drained, the task settles `done`.
6. **Attachments** — screenshots, PDFs, and logs ride along with a task
   (Upload files button, drag & drop, or paste): images go to the model as
   real image blocks, PDF/text extracts are injected into the session
   prompts, and thumbnails show in the task detail.

## Anti-runaway and safety

- **Fail-loop / poll-loop detectors** abort runs that repeat an identical
  failing tool call or an identical read-only poll (3 strikes), settling the
  work item `exhausted` so the planner pivots.
- **Round-acceptance contract** + **budget gates** (task-wide tool-call
  budget, per-work turn caps, settlement wrap-up round on budget exhaustion).
- **Workspace confinement**: file tools are path-guarded to the repo root;
  Bash is operator-trusted in v1 (see docs/DESIGN.md for the sandbox layer).
- **Untrusted-output boundary**: all tool output is nonce-framed as data;
  repo content can carry prompt injection and is treated as such.
- **Terminal routing**: `done` vs `blocked` vs `exhausted` are distinct
  outcomes; nothing failed is silently counted as completed.

## Layout

```
cmd/airtex        CLI (run / status / show)
internal/loop     orchestration engine: planner loop, worker pool, claims, sweep
internal/roles    planner + worker agent roles, tools, prompts, guards, capture
internal/db       SQLite store: tasks, graph, claims, activities, evidence, progress
internal/mockllm  scripted LLM provider used by the end-to-end test
docs/DESIGN.md    the agentic-loop design and its ARTEX lineage
```

## Tests

```bash
go test ./...
```

`internal/loop`'s `TestEndToEndLoop` runs the complete autonomous cycle
against a scripted mock LLM through Norma's real streaming protocol: planner
dispatches, an early `prove_goal` is refused (fail-closed), a worker runs a
real shell command, binds verified evidence, records a provenance-checked
fact, settles, and the planner proves the goal and completes the task.
## Web UI (Vite + React)

A Vite React frontend lives in `web/` and talks to the Go server's REST + SSE
API (`internal/server`):

```bash
# terminal 1 — API + built UI on :8790
go build -o airtex.exe ./cmd/airtex
./airtex.exe serve --db airtex.db --web web/dist

# terminal 2 — dev mode with hot reload (proxies /api to :8790)
cd web && npm install && npm run dev   # http://localhost:5173
```

The UI shows the task list, the goal/work/fact/evidence graph per task
(provenance badges are the server-computed ones), and a live activity feed
streamed over server-sent events — the same audit trail the engine writes and
the provenance checks verify against. Pause/Resume control the task from the
header. `npm run build` produces `web/dist`, which `airtex serve --web` hosts
with an SPA fallback.
