# AIRtex design: the agentic loop, ported from ARTEX

AIRtex implements the orchestration patterns documented exhaustively in
ARTEX's `docs/AGENT-LOOP.md` (the reference anatomy of an autonomous
goal-driven agent system), reskinned for software development. This doc maps
every ARTEX learning to its AIRtex implementation and records the deliberate
divergences.

## The closed loop

```mermaid
flowchart TD
    A["goal (airtex run --goal)"] --> B["Engine.startTask<br/>(internal/loop/engine.go)"]
    B --> P["plannerLoop<br/>edge / heartbeat / recovery"]
    P --> Q["Planner.Plan<br/>Norma session, ModeBypass"]
    Q -->|"add_work (cites goal)"| F["frontier<br/>nodes kind=work state=open"]
    F --> W["workerLoop claims<br/>ClaimWork CAS + token"]
    W --> X["Worker.Execute<br/>Norma turn loop + guards"]
    X -->|"record_fact / record_evidence"| G["write-back:<br/>nodes + activities + evidence"]
    G -->|"Task.NotifyDone"| P
    X -->|"settled done/blocked/exhausted"| P
    Q -->|"prove_goal (fail-closed) / goal_met"| D["task done"]
    D --> S["StopAll: loops exit"]
```

The recursion is a database cycle, not a call stack (ARTEX §2.3): the planner
is re-invoked from scratch each round with a fresh snapshot of the graph;
continuity lives in SQLite, never in memory.

## Layer mapping

| ARTEX (security testing) | AIRtex (software development) | Where |
|---|---|---|
| task + goal decomposition | same, `--decompose` strict JSON contract | `internal/loop/decompose.go` |
| planner ("intent" dispatch) | planner (work-item dispatch, cites goal) | `internal/roles/planner.go` |
| worker (exploration intent) | worker (implementation work item) | `internal/roles/worker.go` |
| exploration graph (nodes/edges) | goal/work/fact/artifact graph | `internal/db/schema.sql`, `nodes.go` |
| intent frontier + claim tokens | work frontier + claim tokens | `internal/db/claims.go` |
| activity log + fact provenance | same, verbatim-evidence check | `activities.go`, `roles/provenance.go` |
| traffic evidence bindings | test/build/lint run bindings | `evidence.go`, `roles/worker.go` |
| prove_goal (traffic-bound) | prove_goal (evidence/fact-bound) | `roles/planner.go` |
| planner_progress retry ladder | same (30s/5min/30min, needs_attention) | `internal/db/planner_progress.go` |
| failloop / antipoll detectors | same (3 identical strikes) | `internal/roles/guards.go` |
| untrusted-output boundary | Norma's framing + fence-stripped loop keys | Norma `harness/untrusted.go` |
| budgets + settlement wrap-up | task tool budget + Norma Settlement | `loop/engine.go`, `roles/worker.go` |
| os.Root-confined file tools | PreToolUse path guard (v1) | `internal/roles/workspace.go` |

## Load-bearing patterns (and where each lives)

1. **Durable state, not memory** — every component reads/writes the store;
   `Engine.startTask` resets leftover claims on boot
   (`ResetRunningWork`), so restarts are safe.
2. **Planner stateless-per-round** — `Planner.Plan` gets a rendered
   situation (triggers + overview + budget note); no conversation carries
   over between rounds.
3. **Claim-lease frontier with token fencing** — `ClaimWork` is a CAS
   (`open → running` + fresh token); `SettleClaim`/`RenewClaim` are fenced on
   `state='running' AND claim_token=? AND claim_expires_at>=now`. A stale
   worker can never overwrite a live claimer. Heartbeat every 15s, TTL 60s,
   sweep returns expired claims.
4. **Trigger queue** — `Task.NotifyDone/NotifyFact/NotifyGoal` append typed
   events; each round drains them so the planner knows *what changed*.
5. **Three wake sources** — edge signal, heartbeat floor, recovery timer
   armed from persisted `planner_progress.next_check`; debounce coalesces.
6. **Round-acceptance contract** — a round must dispatch (`add_work`), park
   (`report_planning_wait`), or complete; otherwise `errNoProgress` → durable
   backoff ladder → `needs_attention`.
7. **Terminal routing** — clean → `done`; MaxTurns/Timeout/loop-detection →
   `exhausted` (re-approachable, never silently coverage); error → `blocked`.
   Every settlement wakes the planner.
8. **Server-computed provenance** — `computeProvenance` verifies evidence
   lines verbatim against recorded `tool_result` activities; the agent never
   sets provenance. `VerifyEvidence` does the same for evidence bindings.
9. **Fail-closed proof** — `prove_goal` refuses without passing evidence
   (exit 0, bound) or a recorded fact; `goal_met` refuses with open goals or
   active work; the goalless branch settles `done` only when goals are met
   and the frontier is drained.
10. **Anti-runaway** — fail-loop and poll-loop detectors cancel runs from
    inside the event fan-in (`captureRunSession`), with nonce-fence stripping
    so identical failures collide despite per-call framing.
11. **Budgets + wrap-up** — task tool-call budget gates new claims and forces
    a wrap-up note into the next round; per-work turn caps clamp sessions;
    Norma's Settlement gives budget-cut runs a bounded write-back round.
12. **Untrusted boundary** — worker sessions run with
    `UntrustedOutputBoundary: true`; repo content is data, never instructions.

## Deliberate divergences from ARTEX

- **SQLite instead of PostgreSQL** — one file, no server; CAS semantics are
  preserved by SQLite's serialized writes. `:memory:` uses a shared-cache DSN
  so pooled connections see one database.
- **No sandbox container in v1** — file tools are path-guarded by a
  PreToolUse hook; Bash is operator-trusted (builds and tests must run). The
  documented upgrade path is ARTEX's `cmd/artex-runner` pattern: a
  token-authenticated runner executing commands in a per-task container.
- **No cold-digest graph compaction yet** — the overview is capped
  (`OverviewCap=30` open work, newest facts/artifacts); the ARTEX
  hot-set/digest folding is a later layer for very long tasks.
- **One planner, N homogeneous workers** — no per-role worker profiles; the
  planner shapes SDLC phases (architect/implement/test/document/review)
  through work-item bodies, which keeps the engine simple and the roles
  interchangeable.
- **Faster clocks** — 500ms debounce and a 120s heartbeat floor (ARTEX:
  800ms/600s) suit shorter dev loops; both are `loop.Options`.

## Verification

- `internal/db`: CAS exclusivity, token fencing, lease-expiry sweep,
  evidence fail-closed verification, planner backoff ladder, terminal
  first-writer-wins.
- `internal/roles`: workspace confinement, fail-loop/poll-loop detection
  (including nonce-framed collisions), canonical input keys, provenance
  computation.
- `internal/loop`: `TestEndToEndLoop` — the full autonomous cycle against a
  scripted mock LLM through Norma's real streaming protocol, including a
  live fail-closed `prove_goal` refusal and server-computed
  provenance=recorded.