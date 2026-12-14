import { useRef, useState } from "react";
import { api } from "../api";

// NewTaskForm creates a task. Attachments (screenshots, PDFs, logs) ride
// along in the same multipart POST: images become model image blocks,
// PDF/text extracts become prompt context.
export function NewTaskForm({ onCreated }: { onCreated: (id: number) => void }) {
  const [open, setOpen] = useState(false);
  const [goal, setGoal] = useState("");
  const [repo, setRepo] = useState("");
  const [decompose, setDecompose] = useState(false);
  const [files, setFiles] = useState<File[]>([]);
  const [busy, setBusy] = useState(false);
  const [err, setErr] = useState<string | null>(null);
  const [drag, setDrag] = useState(false);
  const fileInput = useRef<HTMLInputElement>(null);

  if (!open) {
    return (
      <button className="new-task-btn" onClick={() => setOpen(true)}>
        + New task
      </button>
    );
  }

  const addFiles = (list: FileList | null) => {
    if (!list) return;
    setFiles((prev) => {
      const next = [...prev];
      for (const f of Array.from(list)) {
        if (next.length >= 8) break;
        if (!next.some((p) => p.name === f.name && p.size === f.size)) next.push(f);
      }
      return next;
    });
  };

  const submit = async () => {
    if (!goal.trim()) return;
    setBusy(true);
    setErr(null);
    try {
      const fd = new FormData();
      fd.append("goal", goal.trim());
      fd.append("repo", repo.trim());
      fd.append("decompose", decompose ? "true" : "false");
      for (const f of files) fd.append("files", f, f.name);
      const { id } = await api.createTaskWithFiles(fd);
      setGoal("");
      setRepo("");
      setDecompose(false);
      setFiles([]);
      setOpen(false);
      onCreated(id);
    } catch (e) {
      setErr(String(e));
    } finally {
      setBusy(false);
    }
  };

  return (
    <div
      className={`new-task-form${drag ? " dragging" : ""}`}
      onDragOver={(e) => {
        e.preventDefault();
        setDrag(true);
      }}
      onDragLeave={() => setDrag(false)}
      onDrop={(e) => {
        e.preventDefault();
        setDrag(false);
        addFiles(e.dataTransfer.files);
      }}
      onPaste={(e) => {
        const imgs = Array.from(e.clipboardData?.files ?? []);
        if (imgs.length) addFiles(imgs as unknown as FileList);
      }}
    >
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

      <div className="attach-row">
        <button
          type="button"
          className="upload-btn"
          onClick={() => fileInput.current?.click()}
        >
          <svg
            width="14"
            height="14"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            strokeWidth="2"
            strokeLinecap="round"
            strokeLinejoin="round"
            aria-hidden="true"
          >
            <path d="M21.44 11.05l-9.19 9.19a6 6 0 0 1-8.49-8.49l9.19-9.19a4 4 0 0 1 5.66 5.66l-9.2 9.19a2 2 0 0 1-2.83-2.83l8.49-8.48" />
          </svg>
          Upload files
        </button>
        <span className="attach-hint">images, PDF, logs — or drop / paste here</span>
        <input
          ref={fileInput}
          type="file"
          multiple
          hidden
          accept="image/*,.pdf,.txt,.md,.log,.json,.csv,.yaml,.yml,.go,.py,.js,.ts,.sql,.sh"
          onChange={(e) => {
            addFiles(e.target.files);
            e.target.value = "";
          }}
        />
      </div>

      {files.length > 0 && (
        <div className="attach-chips">
          {files.map((f, i) => (
            <span key={`${f.name}-${i}`} className="chip">
              {f.type.startsWith("image/") ? "🖼" : f.name.endsWith(".pdf") ? "📄" : "📃"}{" "}
              {f.name}
              <button
                type="button"
                className="chip-x"
                onClick={() => setFiles((prev) => prev.filter((_, j) => j !== i))}
                title="remove"
              >
                ×
              </button>
            </span>
          ))}
        </div>
      )}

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