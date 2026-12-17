import { useCallback, useEffect, useRef, useState } from "react";
import { api, isTerminal, streamActivities, type Activity, type Task, type TaskDetail } from "./api";
import { TaskList } from "./components/TaskList";
import { NewTaskForm } from "./components/NewTaskForm";
import { TaskDetail as TaskDetailView } from "./components/TaskDetail";
import { ActivityFeed } from "./components/ActivityFeed";
import { SettingsPanel } from "./components/SettingsPanel";

export default function App() {
  const [tasks, setTasks] = useState<Task[]>([]);
  const [selected, setSelected] = useState<number | null>(null);
  const [detail, setDetail] = useState<TaskDetail | null>(null);
  const [activities, setActivities] = useState<Activity[]>([]);
  const [error, setError] = useState<string | null>(null);
  const lastActivityId = useRef(0);

  const refreshTasks = useCallback(async () => {
    try {
      const ts = await api.tasks();
      setTasks(ts);
      setError(null);
    } catch (e) {
      setError(String(e));
    }
  }, []);

  const refreshDetail = useCallback(async (id: number) => {
    try {
      const d = await api.task(id);
      setDetail(d);
      setError(null);
    } catch (e) {
      setError(String(e));
    }
  }, []);

  // Task list polling: cheap, and the store is the source of truth.
  useEffect(() => {
    refreshTasks();
    const t = setInterval(refreshTasks, 3000);
    return () => clearInterval(t);
  }, [refreshTasks]);

  // Detail polling while the selected task is alive (SSE drives the feed).
  useEffect(() => {
    if (selected == null) {
      setDetail(null);
      return;
    }
    refreshDetail(selected);
    const t = setInterval(() => refreshDetail(selected), 2500);
    return () => clearInterval(t);
  }, [selected, refreshDetail]);

  // Activity feed: initial page + SSE stream, resumed from the last id.
  useEffect(() => {
    if (selected == null) {
      setActivities([]);
      lastActivityId.current = 0;
      return;
    }
    let cancelled = false;
    const id = selected;
    (async () => {
      try {
        const page = await api.activities(id, 0);
        if (cancelled) return;
        setActivities(page);
        if (page.length) lastActivityId.current = page[page.length - 1].id;
      } catch {
        /* stream will retry */
      }
    })();
    const stream = streamActivities(id, (a) => {
      if (a.id <= lastActivityId.current) return;
      lastActivityId.current = a.id;
      setActivities((prev) => {
        const next = [...prev, a];
        return next.length > 500 ? next.slice(next.length - 500) : next;
      });
    });
    return () => {
      cancelled = true;
      stream.close();
    };
  }, [selected]);

  const task = detail?.task ?? tasks.find((t) => t.id === selected) ?? null;
  const running = task && !isTerminal(task);

  return (
    <div className="app">
      <aside className="sidebar">
        <div className="brand">
          <span className="brand-mark">◈</span> AIRtex
          <span className="brand-sub">agentic development loop</span>
        </div>
        <NewTaskForm onCreated={(id) => setSelected(id)} />
        <TaskList
          tasks={tasks}
          selected={selected}
          onSelect={setSelected}
        />
        <SettingsPanel />
      </aside>
      <main className="main">
        {error && <div className="error-bar">API error: {error}</div>}
        {!task && (
          <div className="empty">
            <h2>No task selected</h2>
            <p>
              Start a task with a goal — the planner decomposes it, workers
              implement and test, and every claim is verified against recorded
              evidence before a goal closes.
            </p>
          </div>
        )}
        {task && (
          <>
            <TaskDetailView
              detail={detail}
              onPause={() => api.pause(task.id).then(refreshTasks)}
              onResume={() => api.resume(task.id).then(refreshTasks)}
            />
            <ActivityFeed
              activities={activities}
              live={Boolean(running)}
              nodeId={null}
            />
          </>
        )}
      </main>
    </div>
  );
}