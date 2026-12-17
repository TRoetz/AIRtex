// API client + types for the AIRtex HTTP server (internal/server).

export interface Task {
  id: number;
  description: string;
  goal: string;
  repo: string;
  status: "created" | "running" | "paused" | "done" | "failed" | "timeout";
  paused: boolean;
  created_at: number;
  settled_at: number;
  open_work: number;
  running_work: number;
  done_work: number;
  goals_open: number;
  goals_met: number;
}

export interface Node {
  id: number;
  task_id: number;
  kind: "goal" | "work" | "fact" | "artifact";
  state: string;
  title: string;
  body: string;
  priority: number;
  goal_id: number;
  provenance: string; // fact: recorded|operator|unverified (server-computed)
  confidence: string; // fact: observed|inferred|speculative
  blocked_reason: string;
  created_at: number;
  updated_at: number;
}

export interface Evidence {
  id: number;
  task_id: number;
  node_id: number;
  kind: "test_run" | "build" | "lint" | "command";
  command: string;
  exit_code: number;
  excerpt: string;
  activity_id: number;
  created_at: number;
}

export interface Attachment {
  id: number;
  task_id: number;
  name: string;
  mime: string;
  kind: "image" | "pdf" | "text" | "other";
  size: number;
  created_at: number;
}

export interface Activity {
  id: number;
  task_id: number;
  node_id: number;
  session: string;
  role: string; // planner|worker|"")
  kind: string; // tool_use|tool_result|text|result
  tool: string;
  summary: string;
  detail: string;
  is_error: boolean;
  created_at: number;
}

export interface TaskDetail {
  task: Task;
  goals: Node[];
  open_work: Node[];
  running_work: Node[];
  done_work: Node[];
  blocked_work: Node[];
  exhausted_work: Node[];
  facts: Node[];
  artifacts: Node[];
  evidence: Evidence[];
  attachments: Attachment[];
}

async function getJSON<T>(url: string): Promise<T> {
  const res = await fetch(url);
  if (!res.ok) throw new Error(`${url}: ${res.status}`);
  return res.json() as Promise<T>;
}

// The Go server guarantees non-null slices (empty list, never null); the
// ?? [] fallbacks below are belt-and-braces for hand-rolled backends.
function withEmptyLists<T extends object>(d: T, keys: (keyof T)[]): T {
  for (const k of keys) {
    const v = d[k];
    if (v == null) Object.assign(d, { [k]: [] });
  }
  return d;
}

const DETAIL_LIST_KEYS = [
  "goals", "open_work", "running_work", "done_work", "blocked_work",
  "exhausted_work", "facts", "artifacts", "evidence", "attachments",
] as const satisfies readonly (keyof TaskDetail)[];

export interface Settings {
  playbook: boolean;
  llm: { format: string; model: string; base_url: string; api_key_set: boolean };
}

export interface SettingsPatch {
  playbook?: boolean;
  llm?: { format?: string; model?: string; base_url?: string; api_key?: string };
}

export const api = {
  tasks: async () => (await getJSON<Task[]>("/api/tasks")) ?? [],
  task: async (id: number) =>
    withEmptyLists(await getJSON<TaskDetail>(`/api/tasks/${id}`), [...DETAIL_LIST_KEYS]),
  activities: async (id: number, after: number) =>
    (await getJSON<Activity[]>(`/api/tasks/${id}/activities?after=${after}&limit=200`)) ?? [],
  createTask: (body: { goal: string; repo: string; decompose: boolean }) =>
    fetch("/api/tasks", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body),
    }).then(async (res) => {
      if (!res.ok) {
        const err = (await res.json().catch(() => ({}))) as { error?: string };
        throw new Error(err.error ?? res.statusText);
      }
      return res.json() as Promise<{ id: number }>;
    }),
  createTaskWithFiles: (fd: FormData) =>
    fetch("/api/tasks", { method: "POST", body: fd }).then(async (res) => {
      if (!res.ok) {
        const err = (await res.json().catch(() => ({}))) as { error?: string };
        throw new Error(err.error ?? res.statusText);
      }
      return res.json() as Promise<{ id: number }>;
    }),
  pause: (id: number) => post(`/api/tasks/${id}/pause`),
  resume: (id: number) => post(`/api/tasks/${id}/resume`),
  settings: async () => (await getJSON<Settings>("/api/settings")) as Settings,
  saveSettings: (body: SettingsPatch) =>
    fetch("/api/settings", {
      method: "PUT",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body),
    }).then(async (res) => {
      if (!res.ok) {
        const err = (await res.json().catch(() => ({}))) as { error?: string };
        throw new Error(err.error ?? res.statusText);
      }
      return res.json() as Promise<Settings>;
    }),
};

async function post(url: string) {
  const res = await fetch(url, { method: "POST" });
  if (!res.ok) throw new Error(`${url}: ${res.status}`);
}

// useActivityStream subscribes to the task's SSE audit trail and appends
// events. Reconnects resume from the last seen activity id (the server's
// durability boundary is the DB, so a dropped stream loses nothing).
export function streamActivities(
  taskId: number,
  onEvent: (a: Activity) => void,
  lastId = 0,
): { close: () => void } {
  const es = new EventSource(`/api/tasks/${taskId}/events?after=${lastId}`);
  es.onmessage = (ev) => {
    try {
      onEvent(JSON.parse(ev.data) as Activity);
    } catch {
      // ignore malformed frames
    }
  };
  return { close: () => es.close() };
}

export const TERMINAL: Record<string, true> = {
  done: true,
  failed: true,
  timeout: true,
};

export function isTerminal(t: Task): boolean {
  return TERMINAL[t.status] === true;
}