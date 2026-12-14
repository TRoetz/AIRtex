import { useState } from "react";
import { api } from "../api";

export function NewTaskForm({ onCreated }: { onCreated: (id: number) => void }) {
  const [open, setOpen] = useState(false);
  const [goal, setGoal] = useState("");
  const [repo, setRepo] = useState("");
  const [decompose, setDecompose] = useState(false);
  const [busy, setBusy] = useState(false);
  const [err, setErr] = useState<string | null>(null);

  if (!open) {
    return (
      <button className="new-task-btn" onClick={() => setOpen(true)}>
        + New task
      </button>
    );
  }

  const submit = async () => {
    if (!goal.trim()) return;
    setBusy(true);
    setErr(null);
    try {
      const { id } = await api.createTask({ goal: goal.trim(), repo: repo.trim(), decompose });
      setGoal("");
      setRepo("");
      setDecompose(false);
      setOpen(false);
      onCreated(id);
    } catch (e) {
      setErr(String(e));
    } finally {
      setBusy(false);
    }
  };

  return (
    <div className="new-task-form">
      <textarea
        placeholder="Goal — e.g. add a /health endpoint with a test"
        value={goal}
        onChange={(e) => setGoal(e.target.value)}
        rows={3}
      />
      <input
        placeholder="Repo directory (default: server cwd)"
        value={repo}
        onChange={(e) => setRepo(e.target.value)}
      />
      <label className="check">
        <input
          type="checkbox"
          checked={decompose}
          onChange={(e) => setDecompose(e.target.checked)}
        />{" "}
        decompose into goals first (strict LLM contract)
      </label>
      {err && <div className="form-err">{err}</div>}
      <div className="form-actions">
        <button onClick={submit} disabled={busy || !goal.trim()}>
          {busy ? "Starting…" : "Start task"}
        </button>
        <button className="secondary" onClick={() => setOpen(false)}>
          Cancel
        </button>
      </div>
    </div>
  );
}