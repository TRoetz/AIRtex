import type { Task } from "../api";
import { StatusBadge } from "./StatusBadge";

export function TaskList({
  tasks,
  selected,
  onSelect,
}: {
  tasks: Task[];
  selected: number | null;
  onSelect: (id: number) => void;
}) {
  if (tasks.length === 0) {
    return <div className="task-list-empty">No tasks yet.</div>;
  }
  return (
    <div className="task-list">
      {tasks.map((t) => (
        <button
          key={t.id}
          className={`task-item${t.id === selected ? " selected" : ""}`}
          onClick={() => onSelect(t.id)}
        >
          <div className="task-item-head">
            <span className="task-id">#{t.id}</span>
            <StatusBadge status={t.status} paused={t.paused} />
          </div>
          <div className="task-goal" title={t.goal}>
            {t.goal}
          </div>
          <div className="task-counts">
            {t.goals_met}/{t.goals_met + t.goals_open} goals · {t.done_work}✓{" "}
            {t.running_work}▶ {t.open_work}○
          </div>
        </button>
      ))}
    </div>
  );
}