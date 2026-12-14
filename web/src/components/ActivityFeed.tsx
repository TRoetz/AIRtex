import { useEffect, useRef, useState } from "react";
import type { Activity } from "../api";

// ActivityFeed renders the audit trail live (SSE) — the ARTEX-style log
// view: role, tool, one-line summary, expandable detail, errors in red.
export function ActivityFeed({
  activities,
  live,
  nodeId,
}: {
  activities: Activity[];
  live: boolean;
  nodeId: number | null; // reserved: filter to one work item
}) {
  const bottom = useRef<HTMLDivElement>(null);
  const [autoScroll, setAutoScroll] = useState(true);
  const [filter, setFilter] = useState("");

  useEffect(() => {
    if (autoScroll) bottom.current?.scrollIntoView({ block: "end" });
  }, [activities.length, autoScroll]);

  const shown = activities.filter((a) => {
    if (nodeId != null && a.node_id !== nodeId && a.node_id !== 0) return false;
    if (!filter) return true;
    const f = filter.toLowerCase();
    return (
      a.tool.toLowerCase().includes(f) ||
      a.summary.toLowerCase().includes(f) ||
      a.role.toLowerCase().includes(f)
    );
  });

  return (
    <div className="feed">
      <div className="feed-head">
        <h3>
          Activity{" "}
          <span className={`live-dot${live ? " on" : ""}`} title={live ? "streaming" : "idle"} />
        </h3>
        <input
          className="feed-filter"
          placeholder="filter (tool, text, role)…"
          value={filter}
          onChange={(e) => setFilter(e.target.value)}
        />
        <label className="check">
          <input
            type="checkbox"
            checked={autoScroll}
            onChange={(e) => setAutoScroll(e.target.checked)}
          />{" "}
          follow
        </label>
      </div>
      <div
        className="feed-body"
        onScroll={(e) => {
          const el = e.currentTarget;
          const nearBottom = el.scrollHeight - el.scrollTop - el.clientHeight < 40;
          if (!nearBottom && autoScroll) setAutoScroll(false);
        }}
      >
        {shown.map((a) => (
          <ActivityRow key={a.id} a={a} />
        ))}
        {shown.length === 0 && <div className="feed-empty">No activity yet.</div>}
        <div ref={bottom} />
      </div>
    </div>
  );
}

function ActivityRow({ a }: { a: Activity }) {
  const [open, setOpen] = useState(false);
  const kindCls =
    a.kind === "tool_result" && a.is_error
      ? "act-err"
      : a.kind === "tool_use"
        ? "act-tool"
        : a.kind === "result"
          ? "act-result"
          : "act-text";
  return (
    <div className={`act ${kindCls}`} onClick={() => setOpen(!open)}>
      <span className="act-role">{a.role || "sys"}</span>
      <span className="act-kind">
        {a.kind === "tool_use" ? `▶ ${a.tool}` : a.kind === "tool_result" ? `◀ ${a.tool}` : a.kind}
      </span>
      <span className="act-summary">{a.summary || a.detail.slice(0, 160)}</span>
      {open && <pre className="act-detail">{a.detail}</pre>}
    </div>
  );
}