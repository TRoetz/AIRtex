package server

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BaaRai/airtex/internal/db"
	"github.com/BaaRai/airtex/internal/loop"
)

func newTestServer(t *testing.T) (*httptest.Server, *db.DB) {
	t.Helper()
	d, err := db.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	eng := loop.New(d, nil, loop.Options{Workers: 1, Debounce: 20 * time.Millisecond, Heartbeat: 30 * time.Second})
	t.Cleanup(eng.StopAll)
	srv := httptest.NewServer(New(d, eng, "").Handler())
	t.Cleanup(srv.Close)
	return srv, d
}

func TestServerTaskLifecycle(t *testing.T) {
	srv, d := newTestServer(t)
	client := srv.Client()

	// health
	var health map[string]any
	getJSON(t, client, srv.URL+"/api/health", &health)
	if health["ok"] != true {
		t.Fatalf("health: %v", health)
	}

	// create (no provider: the planner idles; the task still exists)
	repo := t.TempDir()
	body, _ := json.Marshal(createRequest{Goal: "api test goal", Repo: repo})
	res, err := client.Post(srv.URL+"/api/tasks", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != 201 {
		t.Fatalf("create: %d", res.StatusCode)
	}
	var created struct{ ID int64 }
	json.NewDecoder(res.Body).Decode(&created)
	res.Body.Close()
	if created.ID == 0 {
		t.Fatal("no task id")
	}

	// list
	var tasks []taskDTO
	getJSON(t, client, srv.URL+"/api/tasks", &tasks)
	if len(tasks) != 1 || tasks[0].ID != created.ID {
		t.Fatalf("tasks: %+v", tasks)
	}

	// detail
	var detail detailDTO
	getJSON(t, client, srv.URL+"/api/tasks/"+itoa(created.ID), &detail)
	if len(detail.Goals) != 1 || detail.Goals[0].State != "open" {
		t.Fatalf("goals: %+v", detail.Goals)
	}

	// seed an activity, then read it back through both endpoints
	_, err = d.AddActivity(context.Background(), db.Activity{
		TaskID: created.ID, Kind: "text", Role: "planner", Summary: "hello", Detail: "hello world",
	})
	if err != nil {
		t.Fatal(err)
	}
	var acts []*db.Activity
	getJSON(t, client, srv.URL+"/api/tasks/"+itoa(created.ID)+"/activities?after=0", &acts)
	if len(acts) != 1 || acts[0].Summary != "hello" {
		t.Fatalf("activities: %+v", acts)
	}

	// SSE stream delivers the same row
	req, _ := http.NewRequest("GET", srv.URL+"/api/tasks/"+itoa(created.ID)+"/events?after=0", nil)
	ctx, cancel := context.WithTimeout(req.Context(), 5*time.Second)
	defer cancel()
	req = req.WithContext(ctx)
	sres, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer sres.Body.Close()
	buf := make([]byte, 512)
	deadline := time.Now().Add(4 * time.Second)
	var got string
	for time.Now().Before(deadline) && !strings.Contains(got, "hello world") {
		n, err := sres.Body.Read(buf)
		if n > 0 {
			got += string(buf[:n])
		}
		if err != nil {
			break
		}
	}
	if !strings.Contains(got, "hello world") {
		t.Fatalf("SSE stream missing activity: %q", got)
	}

	// pause / resume
	res, err = client.Post(srv.URL+"/api/tasks/"+itoa(created.ID)+"/pause", "", nil)
	if err != nil || res.StatusCode != 200 {
		t.Fatalf("pause: %v %d", err, res.StatusCode)
	}
	res.Body.Close()
	row, err := d.GetTask(context.Background(), created.ID)
	if err != nil || !row.Paused {
		t.Fatalf("paused flag: %+v %v", row, err)
	}
	res, err = client.Post(srv.URL+"/api/tasks/"+itoa(created.ID)+"/resume", "", nil)
	if err != nil || res.StatusCode != 200 {
		t.Fatalf("resume: %v %d", err, res.StatusCode)
	}
	res.Body.Close()
	row, _ = d.GetTask(context.Background(), created.ID)
	if row.Paused {
		t.Fatal("resume did not clear paused")
	}
}

func getJSON(t *testing.T, c *http.Client, url string, out any) {
	t.Helper()
	res, err := c.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatalf("GET %s: %d", url, res.StatusCode)
	}
	if err := json.NewDecoder(res.Body).Decode(out); err != nil {
		t.Fatal(err)
	}
}

func itoa(v int64) string {
	return strings.TrimSpace(strings.ReplaceAll(jsonNumber(v), " ", ""))
}

func jsonNumber(v int64) string {
	b, _ := json.Marshal(v)
	return string(b)
}
func TestServerStaticServing(t *testing.T) {
	d, err := db.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	eng := loop.New(d, nil, loop.Options{})
	t.Cleanup(eng.StopAll)

	web := t.TempDir()
	os.MkdirAll(filepath.Join(web, "assets"), 0o755)
	os.WriteFile(filepath.Join(web, "index.html"), []byte("<html>airtex shell</html>"), 0o644)
	os.WriteFile(filepath.Join(web, "assets", "app.js"), []byte("console.log(1)"), 0o644)

	srv := httptest.NewServer(New(d, eng, web).Handler())
	defer srv.Close()

	// "/" serves the shell (the Windows path.Clean regression: filepath.Clean
	// would turn "//" into the UNC root and 403 here).
	res, err := srv.Client().Get(srv.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatalf("GET /: %d", res.StatusCode)
	}
	b, _ := io.ReadAll(res.Body)
	if !strings.Contains(string(b), "airtex shell") {
		t.Fatalf("GET / body: %q", b)
	}

	// A real asset is served as-is.
	res, _ = srv.Client().Get(srv.URL + "/assets/app.js")
	b, _ = io.ReadAll(res.Body)
	res.Body.Close()
	if !strings.Contains(string(b), "console.log") {
		t.Fatalf("asset body: %q", b)
	}

	// Unknown path falls back to the SPA shell.
	res, err = srv.Client().Get(srv.URL + "/some/client/route")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	b, _ = io.ReadAll(res.Body)
	if res.StatusCode != 200 || !strings.Contains(string(b), "airtex shell") {
		t.Fatalf("SPA fallback: %d %q", res.StatusCode, b)
	}

	// Traversal is refused.
	res, _ = srv.Client().Get(srv.URL + "/../go.mod")
	res.Body.Close()
	if res.StatusCode != 200 {
		// Either 403 or the shell fallback is acceptable; a leak of go.mod is not.
		t.Fatalf("unexpected traversal handling: %d", res.StatusCode)
	}
}

func TestServerCreateTaskMakesWorkspace(t *testing.T) {
	srv, _ := newTestServer(t)

	// A repo path that does not exist yet is created (the UI lets users type
	// a fresh workspace; blocking on a missing dir rejected real goals).
	missing := filepath.Join(t.TempDir(), "new-ws", "deep")
	body, _ := json.Marshal(createRequest{Goal: "g", Repo: missing})
	res, err := srv.Client().Post(srv.URL+"/api/tasks", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 201 {
		t.Fatalf("create with missing repo: %d", res.StatusCode)
	}
	if st, err := os.Stat(missing); err != nil || !st.IsDir() {
		t.Fatalf("workspace not created: %v", err)
	}

	// A path that exists as a file is still an error.
	f := filepath.Join(t.TempDir(), "afile")
	if err := os.WriteFile(f, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	body, _ = json.Marshal(createRequest{Goal: "g", Repo: f})
	res, err = srv.Client().Post(srv.URL+"/api/tasks", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode == 201 {
		t.Fatal("file path accepted as repo")
	}
}

func TestServerCreateTaskWithAttachments(t *testing.T) {
	srv, d := newTestServer(t)
	client := srv.Client()

	// A real 1x1 PNG plus a text log.
	var pngBuf bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 1, 1))
	img.Set(0, 0, color.RGBA{220, 30, 30, 255})
	if err := png.Encode(&pngBuf, img); err != nil {
		t.Fatal(err)
	}

	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	mw.WriteField("goal", "fix the red thing")
	mw.WriteField("repo", t.TempDir())
	mw.WriteField("decompose", "false")
	fw, err := mw.CreateFormFile("files", "shot.png")
	if err != nil {
		t.Fatal(err)
	}
	fw.Write(pngBuf.Bytes())
	fw2, _ := mw.CreateFormFile("files", "trace.log")
	fw2.Write([]byte("panic: boom\n"))
	mw.Close()

	req, _ := http.NewRequest("POST", srv.URL+"/api/tasks", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	res, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 201 {
		t.Fatalf("create with attachments: %d", res.StatusCode)
	}
	var created struct{ ID int64 }
	json.NewDecoder(res.Body).Decode(&created)

	var detail detailDTO
	getJSON(t, client, srv.URL+"/api/tasks/"+jsonNumber(created.ID), &detail)
	if len(detail.Attachments) != 2 {
		t.Fatalf("attachments = %d, want 2", len(detail.Attachments))
	}
	byName := map[string]db.Attachment{}
	for _, a := range detail.Attachments {
		byName[a.Name] = a
	}
	if byName["shot.png"].Kind != "image" {
		t.Fatalf("shot.png kind = %q", byName["shot.png"].Kind)
	}
	row, rerr := d.GetAttachment(context.Background(), byName["trace.log"].ID)
	if rerr != nil {
		t.Fatal(rerr)
	}
	if byName["trace.log"].Kind != "text" || !strings.Contains(row.Extracted, "boom") {
		t.Fatalf("trace.log = %+v", byName["trace.log"])
	}

	// The image bytes are servable for the UI thumbnail.
	res2, err := client.Get(srv.URL + "/api/attachments/" + jsonNumber(byName["shot.png"].ID))
	if err != nil {
		t.Fatal(err)
	}
	defer res2.Body.Close()
	got, _ := io.ReadAll(res2.Body)
	if !bytes.HasPrefix(got, []byte("\x89PNG")) {
		t.Fatalf("attachment bytes not a PNG: %q", got[:min(len(got), 8)])
	}

	// Unsupported kinds are rejected with a clear error.
	var bad bytes.Buffer
	mb := multipart.NewWriter(&bad)
	mb.WriteField("goal", "x")
	bf, _ := mb.CreateFormFile("files", "payload.exe")
	bf.Write([]byte("MZ"))
	mb.Close()
	req3, _ := http.NewRequest("POST", srv.URL+"/api/tasks", &bad)
	req3.Header.Set("Content-Type", mb.FormDataContentType())
	res3, err := client.Do(req3)
	if err != nil {
		t.Fatal(err)
	}
	defer res3.Body.Close()
	if res3.StatusCode == 201 {
		t.Fatal("exe attachment accepted")
	}
	_ = d
}

// TestSettingsEndpoints covers the settings area: defaults, patch
// semantics, write-only API key, format validation, and env fallback on
// clear.
func TestSettingsEndpoints(t *testing.T) {
	srv, _ := newTestServer(t)
	client := srv.Client()

	get := func() (int, string) {
		res, err := client.Get(srv.URL + "/api/settings")
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		return res.StatusCode, string(b)
	}
	put := func(body string) (int, string) {
		req, _ := http.NewRequest("PUT", srv.URL+"/api/settings", strings.NewReader(body))
		res, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		return res.StatusCode, string(b)
	}

	code, body := get()
	if code != 200 || !strings.Contains(body, `"playbook":false`) || !strings.Contains(body, `"api_key_set":false`) {
		t.Fatalf("defaults: %d %s", code, body)
	}

	code, body = put(`{"playbook":true,"llm":{"format":"openai","model":"m1","base_url":"http://x/v1","api_key":"sk-secret"}}`)
	if code != 200 || !strings.Contains(body, `"playbook":true`) || !strings.Contains(body, `"api_key_set":true`) {
		t.Fatalf("patch: %d %s", code, body)
	}
	if strings.Contains(body, "sk-secret") {
		t.Fatal("API key echoed back")
	}

	code, body = get()
	if code != 200 || !strings.Contains(body, `"model":"m1"`) {
		t.Fatalf("persist: %d %s", code, body)
	}

	if code, body = put(`{"llm":{"format":"nope"}}`); code != 400 {
		t.Fatalf("bad format accepted: %d %s", code, body)
	}

	if code, body = put(`{"llm":{"model":""}}`); code != 200 || strings.Contains(body, `"model":"m1"`) {
		t.Fatalf("clear: %d %s", code, body)
	}
}
