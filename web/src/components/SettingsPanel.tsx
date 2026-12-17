import { useEffect, useState } from "react";
import { api, type Settings } from "../api";

// SettingsPanel is the server-wide settings area: the LLM the agents use and
// the engineering-playbook opt-in (default off). Saved changes apply to
// newly started sessions; the API key is write-only (never returned by the
// API — only whether one is stored).
export function SettingsPanel() {
  const [open, setOpen] = useState(false);
  const [loaded, setLoaded] = useState<Settings | null>(null);
  const [format, setFormat] = useState("anthropic");
  const [model, setModel] = useState("");
  const [baseURL, setBaseURL] = useState("");
  const [apiKey, setApiKey] = useState("");
  const [playbook, setPlaybook] = useState(false);
  const [busy, setBusy] = useState(false);
  const [msg, setMsg] = useState<string | null>(null);

  useEffect(() => {
    if (!open) return;
    api
      .settings()
      .then((s) => {
        setLoaded(s);
        setFormat(s.llm.format || "anthropic");
        setModel(s.llm.model);
        setBaseURL(s.llm.base_url);
        setPlaybook(s.playbook);
      })
      .catch((e) => setMsg(String(e)));
  }, [open]);

  const save = async () => {
    setBusy(true);
    setMsg(null);
    try {
      const s = await api.saveSettings({
        playbook,
        llm: {
          format,
          model,
          base_url: baseURL,
          ...(apiKey ? { api_key: apiKey } : {}),
        },
      });
      setLoaded(s);
      setApiKey("");
      setMsg("Saved — applies to newly started sessions.");
    } catch (e) {
      setMsg(String(e));
    }
    setBusy(false);
  };

  return (
    <div className="settings">
      <button type="button" className="settings-btn" onClick={() => setOpen(!open)}>
        {open ? "✕ close settings" : "⚙ settings"}
      </button>
      {open && (
        <div className="settings-panel">
          <label className="settings-field">
            LLM format
            <select value={format} onChange={(e) => setFormat(e.target.value)}>
              <option value="anthropic">anthropic</option>
              <option value="openai">openai</option>
              <option value="openai-responses">openai-responses</option>
            </select>
          </label>
          <label className="settings-field">
            Model
            <input
              type="text"
              value={model}
              placeholder="env AIRTEX_MODEL"
              onChange={(e) => setModel(e.target.value)}
            />
          </label>
          <label className="settings-field">
            Base URL
            <input
              type="text"
              value={baseURL}
              placeholder="env AIRTEX_BASE_URL"
              onChange={(e) => setBaseURL(e.target.value)}
            />
          </label>
          <label className="settings-field">
            API key
            <input
              type="password"
              value={apiKey}
              placeholder={loaded?.llm.api_key_set ? "stored — blank keeps it" : "env fallback"}
              onChange={(e) => setApiKey(e.target.value)}
            />
          </label>
          <label className="check">
            <input
              type="checkbox"
              checked={playbook}
              onChange={(e) => setPlaybook(e.target.checked)}
            />
            Agents may use the engineering playbook
          </label>
          <div className="form-actions">
            <button type="button" onClick={save} disabled={busy}>
              {busy ? "Saving…" : "Save settings"}
            </button>
          </div>
          {msg && <div className="attach-hint">{msg}</div>}
        </div>
      )}
    </div>
  );
}