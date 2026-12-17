// Package server exposes AIRtex over HTTP: a small REST API for the task
// lifecycle plus a server-sent-events stream of the audit trail, and optional
// static hosting of the built web UI. The API mirrors the CLI's views
// (tasks, overview, activities) so the Vite React frontend and the CLI read
// the same durable store.
package server

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/ledongthuc/pdf"

	"github.com/BaaRai/airtex/internal/db"
	"github.com/BaaRai/airtex/internal/loop"
)

// Server wires the engine to HTTP.
type Server struct {
	d     *db.DB
	eng   *loop.Engine
	web   string // optional directory of built frontend assets ("" = API only)
	mux   *http.ServeMux
	start time.Time
}

// New builds the server. web may be "" (API only).
func New(d *db.DB, eng *loop.Engine, web string) *Server {
	s := &Server{d: d, eng: eng, web: web, start: time.Now()}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", s.handleHealth)
	mux.HandleFunc("GET /api/tasks", s.handleTasks)
	mux.HandleFunc("POST /api/tasks", s.handleCreateTask)
	mux.HandleFunc("GET /api/tasks/{id}", s.handleTaskDetail)
	mux.HandleFunc("GET /api/tasks/{id}/activities", s.handleActivities)
	mux.HandleFunc("GET /api/tasks/{id}/events", s.handleEvents)
	mux.HandleFunc("POST /api/tasks/{id}/pause", s.wrapPause(true))
	mux.HandleFunc("POST /api/tasks/{id}/resume", s.wrapPause(false))
	mux.HandleFunc("GET /api/attachments/{id}", s.handleAttachmentBytes)
	mux.HandleFunc("GET /api/settings", s.handleGetSettings)
	mux.HandleFunc("PUT /api/settings", s.handlePutSettings)
	if web != "" {
		mux.HandleFunc("/", s.handleStatic)
	}
	s.mux = mux
	return s
}

// Handler returns the root http.Handler.
func (s *Server) Handler() http.Handler { return s.mux }

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, map[string]any{"ok": true, "uptime_s": int(time.Since(s.start).Seconds())})
}

// ---- tasks -----------------------------------------------------------------

type taskDTO struct {
	ID          int64  `json:"id"`
	Description string `json:"description"`
	Goal        string `json:"goal"`
	Repo        string `json:"repo"`
	Status      string `json:"status"`
	Paused      bool   `json:"paused"`
	CreatedAt   int64  `json:"created_at"`
	SettledAt   int64  `json:"settled_at"`
	OpenWork    int    `json:"open_work"`
	RunningWork int    `json:"running_work"`
	DoneWork    int    `json:"done_work"`
	GoalsOpen   int    `json:"goals_open"`
	GoalsMet    int    `json:"goals_met"`
}

func (s *Server) handleTasks(w http.ResponseWriter, r *http.Request) {
	rows, err := s.d.ListTasks(r.Context())
	if err != nil {
		fail(w, err)
		return
	}
	out := make([]taskDTO, 0, len(rows))
	for _, t := range rows {
		dto := taskDTO{
			ID: t.ID, Description: t.Description, Goal: t.Goal, Repo: t.Repo,
			Status: t.Status, Paused: t.Paused, CreatedAt: t.CreatedAt, SettledAt: t.SettledAt,
		}
		if ov, err := s.d.Overview(r.Context(), t.ID); err == nil {
			dto.OpenWork = ov.FrontierOpen
			dto.RunningWork = ov.WorkCounts["running"]
			dto.DoneWork = ov.WorkCounts["done"]
		}
		dto.GoalsOpen, dto.GoalsMet, _ = mustCountGoals(r, s.d, t.ID)
		out = append(out, dto)
	}
	writeJSON(w, 200, out)
}

func mustCountGoals(r *http.Request, d *db.DB, id int64) (open, met, abandoned int) {
	open, met, abandoned, err := d.CountGoals(r.Context(), id)
	if err != nil {
		return 0, 0, 0
	}
	return open, met, abandoned
}

type createRequest struct {
	Goal      string `json:"goal"`
	Repo      string `json:"repo"`
	Decompose bool   `json:"decompose"`
}

func (s *Server) handleCreateTask(w http.ResponseWriter, r *http.Request) {
	var req createRequest
	var files []*multipart.FileHeader
	if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
		if err := r.ParseMultipartForm(maxAttachTotal); err != nil {
			fail(w, fmt.Errorf("bad multipart body: %w", err))
			return
		}
		req = createRequest{
			Goal:      r.FormValue("goal"),
			Repo:      r.FormValue("repo"),
			Decompose: r.FormValue("decompose") == "true" || r.FormValue("decompose") == "on",
		}
		files = r.MultipartForm.File["files"]
	} else if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		fail(w, fmt.Errorf("bad body: %w", err))
		return
	}
	if strings.TrimSpace(req.Goal) == "" {
		fail(w, errors.New("goal is required"))
		return
	}
	repo := req.Repo
	if repo == "" {
		repo = "."
	}
	abs, err := loop.EnsureRepoDir(repo)
	if err != nil {
		fail(w, err)
		return
	}
	ctx := r.Context()
	var task *loop.Task
	if req.Decompose {
		task, err = s.eng.CreateTaskDecomposed(ctx, req.Goal, req.Goal, abs)
	} else {
		task, err = s.eng.CreateTask(ctx, req.Goal, req.Goal, abs)
	}
	if err != nil {
		fail(w, err)
		return
	}
	if len(files) > maxAttachments {
		fail(w, fmt.Errorf("too many attachments: max %d per task", maxAttachments))
		return
	}
	for _, fh := range files {
		if err := s.storeAttachment(ctx, task.ID(), fh); err != nil {
			fail(w, err)
			return
		}
	}
	writeJSON(w, 201, map[string]any{"id": task.ID()})
}

// Attachment limits: per-file, per-task, and extracted-text caps. Images are
// bounded by the model's image budget downstream; text keeps prompts sane.
const (
	maxAttachments = 8
	maxAttachFile  = 12 << 20  // 12 MiB per file
	maxAttachTotal = 64 << 20  // multipart body cap
	maxTextExtract = 64 << 10  // inline text per file
	maxPDFExtract  = 200 << 10 // extracted PDF text per file
)

var textExtensions = map[string]bool{
	".txt": true, ".md": true, ".log": true, ".json": true, ".csv": true,
	".yaml": true, ".yml": true, ".toml": true, ".go": true, ".py": true,
	".js": true, ".ts": true, ".tsx": true, ".jsx": true, ".rs": true,
	".java": true, ".c": true, ".h": true, ".cpp": true, ".sh": true, ".sql": true,
}

var imageExtensions = map[string]bool{
	".png": true, ".jpg": true, ".jpeg": true, ".webp": true, ".gif": true, ".bmp": true,
}

// classifyAttachment maps a file to the kind the pipeline can feed to models.
func classifyAttachment(name, contentType string) (string, error) {
	ext := strings.ToLower(filepath.Ext(name))
	ct := strings.ToLower(contentType)
	switch {
	case imageExtensions[ext] || strings.HasPrefix(ct, "image/"):
		return "image", nil
	case ext == ".pdf" || ct == "application/pdf":
		return "pdf", nil
	case textExtensions[ext] || strings.HasPrefix(ct, "text/"):
		return "text", nil
	}
	return "", fmt.Errorf("unsupported attachment %q: accepted kinds are images (png/jpeg/webp/gif/bmp), PDF, and text files (logs, traces, source, markdown)", name)
}

// storeAttachment writes one uploaded file beside the store and records its
// row: images keep bytes only; pdf/text kinds also carry extracted text for
// prompt injection.
func (s *Server) storeAttachment(ctx context.Context, taskID int64, fh *multipart.FileHeader) error {
	kind, err := classifyAttachment(fh.Filename, fh.Header.Get("Content-Type"))
	if err != nil {
		return err
	}
	src, err := fh.Open()
	if err != nil {
		return err
	}
	defer src.Close()
	data, err := io.ReadAll(io.LimitReader(src, maxAttachFile+1))
	if err != nil {
		return err
	}
	if len(data) > maxAttachFile {
		return fmt.Errorf("attachment %q exceeds %d MiB", fh.Filename, maxAttachFile>>20)
	}

	ext := strings.ToLower(filepath.Ext(fh.Filename))
	if ext == "" {
		switch kind {
		case "image":
			ext = ".png"
		case "pdf":
			ext = ".pdf"
		default:
			ext = ".txt"
		}
	}
	id, err := randHex(8)
	if err != nil {
		return err
	}
	rel := filepath.Join("attachments", id+ext)
	full := filepath.Join(s.d.Dir(), rel)
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(full, data, 0o644); err != nil {
		return err
	}

	extracted := ""
	switch kind {
	case "pdf":
		if text, err := extractPDFText(full); err == nil {
			extracted = text
		}
		// Unreadable PDFs still attach; the agent sees the name only.
	case "text":
		if len(data) > maxTextExtract {
			data = data[:maxTextExtract]
			extracted = string(data) + "\n…[truncated]"
		} else {
			extracted = string(data)
		}
	}
	_, err = s.d.AddAttachment(ctx, db.Attachment{
		TaskID: taskID, Name: fh.Filename, MIME: fh.Header.Get("Content-Type"),
		Kind: kind, Path: rel, Extracted: capText(extracted, maxPDFExtract), Size: int64(len(data)),
	})
	return err
}

// extractPDFText pulls selectable text from a PDF (scanned PDFs yield none;
// the attachment still carries the file for the agent).
func extractPDFText(path string) (string, error) {
	f, r, err := pdf.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	rd, err := r.GetPlainText()
	if err != nil {
		return "", err
	}
	data, err := io.ReadAll(io.LimitReader(rd, maxPDFExtract+1))
	if err != nil {
		return "", err
	}
	if len(data) > maxPDFExtract {
		return string(data[:maxPDFExtract]) + "\n…[truncated]", nil
	}
	return string(data), nil
}

func capText(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "\n…[truncated]"
}

func randHex(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// handleAttachmentBytes serves an uploaded file (image thumbnails, PDFs).
func (s *Server) handleAttachmentBytes(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		fail(w, db.ErrNotFound)
		return
	}
	a, err := s.d.GetAttachment(r.Context(), id)
	if err != nil {
		fail(w, err)
		return
	}
	full := filepath.Join(s.d.Dir(), filepath.FromSlash(a.Path))
	if a.MIME != "" {
		w.Header().Set("Content-Type", a.MIME)
	}
	http.ServeFile(w, r, full)
}

// ---- task detail -----------------------------------------------------------

type detailDTO struct {
	Task        taskDTO         `json:"task"`
	Goals       []*db.Node      `json:"goals"`
	OpenWork    []*db.Node      `json:"open_work"`
	Running     []*db.Node      `json:"running_work"`
	Done        []*db.Node      `json:"done_work"`
	Blocked     []*db.Node      `json:"blocked_work"`
	Exhaust     []*db.Node      `json:"exhausted_work"`
	Facts       []*db.Node      `json:"facts"`
	Artifacts   []*db.Node      `json:"artifacts"`
	Evidence    []*db.Evidence  `json:"evidence"`
	Attachments []db.Attachment `json:"attachments"`
}

func (s *Server) handleTaskDetail(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		fail(w, err)
		return
	}
	ctx := r.Context()
	row, err := s.d.GetTask(ctx, id)
	if err != nil {
		fail(w, err)
		return
	}
	ov, err := s.d.Overview(ctx, id)
	if err != nil {
		fail(w, err)
		return
	}
	d := detailDTO{
		Task: taskDTO{
			ID: row.ID, Description: row.Description, Goal: row.Goal, Repo: row.Repo,
			Status: row.Status, Paused: row.Paused, CreatedAt: row.CreatedAt, SettledAt: row.SettledAt,
			OpenWork: ov.FrontierOpen, RunningWork: ov.WorkCounts["running"], DoneWork: ov.WorkCounts["done"],
		},
		Goals: ov.Goals, OpenWork: ov.OpenWork, Running: ov.RunningWork,
		Facts: ov.RecentFacts, Artifacts: ov.Artifacts,
	}
	d.Task.GoalsOpen, d.Task.GoalsMet, _ = mustCountGoals(r, s.d, id)
	for _, state := range []string{"done", "blocked", "exhausted"} {
		nodes, _ := s.d.ListNodes(ctx, id, []string{db.KindWork}, state, 50)
		switch state {
		case "done":
			d.Done = nodes
		case "blocked":
			d.Blocked = nodes
		case "exhausted":
			d.Exhaust = nodes
		}
	}
	d.Evidence, _ = s.d.ListEvidence(ctx, id, 0, 100)
	d.Attachments, _ = s.d.ListAttachments(ctx, id)
	// Never marshal null slices: the UI iterates these directly.
	d.Goals = nzList(d.Goals)
	d.OpenWork = nzList(d.OpenWork)
	d.Running = nzList(d.Running)
	d.Done = nzList(d.Done)
	d.Blocked = nzList(d.Blocked)
	d.Exhaust = nzList(d.Exhaust)
	d.Facts = nzList(d.Facts)
	d.Artifacts = nzList(d.Artifacts)
	d.Evidence = nzList(d.Evidence)
	d.Attachments = nzList(d.Attachments)
	writeJSON(w, 200, d)
}

// ---- activities + SSE ------------------------------------------------------

func (s *Server) handleActivities(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		fail(w, err)
		return
	}
	after, _ := strconv.ParseInt(r.URL.Query().Get("after"), 10, 64)
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 || limit > 500 {
		limit = 200
	}
	acts, err := s.d.ActivitiesAfter(r.Context(), id, after, limit)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, 200, nzList(acts))
}

// handleEvents streams the audit trail as server-sent events: the frontend
// subscribes once and receives every tool call, result, and settlement as it
// happens. The DB poll is the durability boundary — a reconnecting client
// resumes with ?after=lastID.
func (s *Server) handleEvents(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	last, _ := strconv.ParseInt(r.URL.Query().Get("after"), 10, 64)
	tick := time.NewTicker(500 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-tick.C:
			acts, err := s.d.ActivitiesAfter(r.Context(), id, last, 200)
			if err != nil {
				log.Printf("[airtex-server] events poll: %v", err)
				continue
			}
			for _, a := range acts {
				b, err := json.Marshal(a)
				if err != nil {
					continue
				}
				fmt.Fprintf(w, "data: %s\n\n", b)
				last = a.ID
			}
			if len(acts) > 0 {
				flusher.Flush()
			}
		}
	}
}

// ---- pause / resume ---------------------------------------------------------

func (s *Server) wrapPause(pause bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := pathID(r)
		if err != nil {
			fail(w, err)
			return
		}
		if pause {
			err = s.eng.Pause(r.Context(), id)
		} else {
			err = s.eng.Resume(r.Context(), id)
		}
		if err != nil {
			fail(w, err)
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true})
	}
}

// ---- static -----------------------------------------------------------------

func (s *Server) handleStatic(w http.ResponseWriter, r *http.Request) {
	// URL paths are slash semantics (path pkg): filepath.Clean("//") would
	// return the Windows UNC root "\\" and break the "/" -> index.html map.
	p := path.Clean("/" + r.URL.Path)
	if p == "/" {
		p = "/index.html"
	}
	full := filepath.Join(s.web, filepath.FromSlash(p))
	// Path-traversal guard: the resolved file must stay under the web root.
	if !strings.HasPrefix(full, filepath.Clean(s.web)+string(os.PathSeparator)) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	if st, err := os.Stat(full); err != nil || st.IsDir() {
		// SPA fallback: unknown paths serve the app shell.
		http.ServeFile(w, r, filepath.Join(s.web, "index.html"))
		return
	}
	http.ServeFile(w, r, full)
}

// ---- settings ----------------------------------------------------------------

// settingsDTO is the settings view: the playbook opt-in plus the LLM the
// agents use. The API key is never returned — only whether one is stored.
type settingsDTO struct {
	Playbook bool           `json:"playbook"`
	LLM      llmSettingsDTO `json:"llm"`
}

type llmSettingsDTO struct {
	Format    string `json:"format"`
	Model     string `json:"model"`
	BaseURL   string `json:"base_url"`
	APIKeySet bool   `json:"api_key_set"`
}

func (s *Server) writeSettings(w http.ResponseWriter, ctx context.Context) {
	playbook, _ := s.d.PlaybookEnabled(ctx)
	format, _ := s.d.GetSetting(ctx, db.SettingLLMFormat)
	model, _ := s.d.GetSetting(ctx, db.SettingLLMModel)
	baseURL, _ := s.d.GetSetting(ctx, db.SettingLLMBaseURL)
	apiKey, _ := s.d.GetSetting(ctx, db.SettingLLMAPIKey)
	writeJSON(w, 200, settingsDTO{
		Playbook: playbook,
		LLM:      llmSettingsDTO{Format: format, Model: model, BaseURL: baseURL, APIKeySet: apiKey != ""},
	})
}

func (s *Server) handleGetSettings(w http.ResponseWriter, r *http.Request) {
	s.writeSettings(w, r.Context())
}

// settingsPutRequest patches settings: absent fields keep their value; ""
// clears (LLM fields then fall back to the environment).
type settingsPutRequest struct {
	Playbook *bool `json:"playbook"`
	LLM      *struct {
		Format  *string `json:"format"`
		Model   *string `json:"model"`
		BaseURL *string `json:"base_url"`
		APIKey  *string `json:"api_key"`
	} `json:"llm"`
}

func (s *Server) handlePutSettings(w http.ResponseWriter, r *http.Request) {
	var req settingsPutRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		fail(w, err)
		return
	}
	ctx := r.Context()
	if req.Playbook != nil {
		v := "off"
		if *req.Playbook {
			v = "on"
		}
		if err := s.d.SetSetting(ctx, db.SettingPlaybook, v); err != nil {
			fail(w, err)
			return
		}
	}
	if l := req.LLM; l != nil {
		set := func(key string, v *string) error {
			if v == nil {
				return nil
			}
			return s.d.SetSetting(ctx, key, *v)
		}
		if l.Format != nil && *l.Format != "" {
			switch strings.ToLower(*l.Format) {
			case "anthropic", "openai", "openai-responses":
			default:
				writeJSON(w, http.StatusBadRequest, map[string]any{"error": "format must be anthropic|openai|openai-responses"})
				return
			}
		}
		if err := set(db.SettingLLMFormat, l.Format); err != nil {
			fail(w, err)
			return
		}
		if err := set(db.SettingLLMModel, l.Model); err != nil {
			fail(w, err)
			return
		}
		if err := set(db.SettingLLMBaseURL, l.BaseURL); err != nil {
			fail(w, err)
			return
		}
		if err := set(db.SettingLLMAPIKey, l.APIKey); err != nil {
			fail(w, err)
			return
		}
	}
	s.writeSettings(w, ctx)
}

// ---- helpers ----------------------------------------------------------------

func pathID(r *http.Request) (int64, error) {
	return strconv.ParseInt(r.PathValue("id"), 10, 64)
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	// The store is the source of truth and every view polls it: heuristic
	// browser caching of these GETs would show stale task state.
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, err error) {
	code := http.StatusInternalServerError
	if errors.Is(err, db.ErrNotFound) {
		code = http.StatusNotFound
	}
	writeJSON(w, code, map[string]any{"error": err.Error()})
}

// Run starts the HTTP server (blocking).
func Run(addr string, h http.Handler) error {
	srv := &http.Server{
		Addr:              addr,
		Handler:           h,
		ReadHeaderTimeout: 10 * time.Second,
	}
	log.Printf("[airtex-server] listening on %s", addr)
	return srv.ListenAndServe()
}

// nzList guarantees a non-nil slice so JSON marshals [] instead of null.
func nzList[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}
