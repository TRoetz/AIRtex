import { useState } from "react";
import { isTerminal, type Node, type TaskDetail } from "../api";
import { StatusBadge } from "./StatusBadge";

export function TaskDetail({
  detail,
  onPause,
  onResume,
}: {
  detail: TaskDetail | null;
  onPause: () => void;
  onResume: () => void;
}) {
  if (!detail) return <div className="detail-loading">Loading…</div>;
  const t = detail.task;
  return (
    <div className="detail">
      <div className="detail-head">
        <div>
          <div className="detail-title">
            <span className="task-id">#{t.id}</span> {t.goal}
          </div>
          <div className="detail-meta">
            <StatusBadge status={t.status} paused={t.paused} />
            <span className="meta-item">repo: {t.repo}</span>
            <span className="meta-item">
              goals {t.goals_met}/{t.goals_met + t.goals_open} met
            </span>
            <span className="meta-item">
              work {t.done_work} done · {t.running_work} running · {t.open_work} open
            </span>
          </div>
        </div>
        <div className="detail-actions">
          {!isTerminal(t) &&
            (t.paused ? (
              <button onClick={onResume}>Resume</button>
            ) : (
              <button className="secondary" onClick={onPause}>
                Pause
              </button>
            ))}
        </div>
      </div>

      <div className="detail-grid">
        <Section title={`Goals (${detail.goals.length})`}>
          {detail.goals.map((g) => (
            <NodeRow key={g.id} node={g} />
          ))}
        </Section>

        <Section
          title={`Work · open (${detail.open_work?.length ?? 0}) · running (${detail.running_work.length})`}
        >
          {detail.running_work.map((w) => (
            <NodeRow key={w.id} node={w} stateOverride="running" />
          ))}
          {detail.open_work.map((w) => (
            <NodeRow key={w.id} node={w} stateOverride="open" />
          ))}
        </Section>

        <Section
          title={`Finished · done (${detail.done_work.length}) · blocked (${detail.blocked_work.length}) · exhausted (${detail.exhausted_work.length})`}
        >
          {detail.done_work.map((w) => (
            <NodeRow key={w.id} node={w} />
          ))}
          {detail.blocked_work.map((w) => (
            <NodeRow key={w.id} node={w} />
          ))}
          {detail.exhausted_work.map((w) => (
            <NodeRow key={w.id} node={w} />
          ))}
        </Section>

        <Section title={`Facts (${detail.facts.length})`}>
          {detail.facts.map((f) => (
            <NodeRow key={f.id} node={f} />
          ))}
        </Section>

        <Section title={`Artifacts (${detail.artifacts.length})`}>
          {detail.artifacts.map((a) => (
            <NodeRow key={a.id} node={a} />
          ))}
        </Section>

        <Section title={`Evidence (${detail.evidence.length})`}>
          {detail.evidence.map((e) => (
            <div key={e.id} className="node-row">
              <div className="node-head">
                <span className={`badge ${e.exit_code === 0 ? "badge-ok" : "badge-err"}`}>
                  {e.kind} exit={e.exit_code}
                </span>
                <span className="node-title">{e.command}</span>
                <span className="node-id">node #{e.node_id}</span>
              </div>
              <pre className="node-body evidence-excerpt">{e.excerpt}</pre>
            </div>
          ))}
        </Section>

        <Section title={`Attachments (${detail.attachments.length})`}>
          {detail.attachments.map((a) => (
            <div key={a.id} className="node-row">
              <div className="node-head">
                <span className="badge badge-muted">{a.kind}</span>
                <span className="node-title">{a.name}</span>
                <span className="node-id">{Math.max(1, Math.round(a.size / 1024))} KB</span>
              </div>
              {a.kind === "image" && (
                <img
                  className="attach-thumb"
                  src={`/api/attachments/${a.id}`}
                  alt={a.name}
                />
              )}
            </div>
          ))}
        </Section>
      </div>
    </div>
  );
}

function Section({ title, children }: { title: string; children: React.ReactNode }) {
  return (
    <section className="detail-section">
      <h3>{title}</h3>
      {children}
    </section>
  );
}

function NodeRow({ node, stateOverride }: { node: Node; stateOverride?: string }) {
  const [open, setOpen] = useState(false);
  const state = stateOverride ?? node.state;
  const stateCls =
    state === "done" || state === "met" || state === "confirmed"
      ? "badge-ok"
      : state === "running"
        ? "badge-run"
        : state === "blocked" || state === "exhausted"
          ? "badge-err"
          : state === "open"
            ? "badge-warn"
            : "badge-muted";
  return (
    <div className="node-row" onClick={() => setOpen(!open)}>
      <div className="node-head">
        <span className={`badge ${stateCls}`}>{state}</span>
        {node.provenance && (
          <span
            className={`badge ${node.provenance === "recorded" ? "badge-ok" : "badge-muted"}`}
            title="server-computed from recorded tool output"
          >
            {node.provenance}
          </span>
        )}
        {node.confidence && <span className="badge badge-muted">{node.confidence}</span>}
        <span className="node-title">{node.title}</span>
        <span className="node-id">#{node.id}</span>
      </div>
      {node.blocked_reason && <div className="node-reason">{node.blocked_reason}</div>}
      {open && <pre className="node-body">{node.body}</pre>}
    </div>
  );
}