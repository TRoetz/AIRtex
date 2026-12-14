package roles

import (
	"context"
	"encoding/json"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/Autumn-27/norma/tool"
)

func TestWorkspaceGuardRewritesAndBlocks(t *testing.T) {
	ws := t.TempDir()
	h, err := NewWorkspaceHook(ws)
	if err != nil {
		t.Fatal(err)
	}
	wh := h.(*workspaceHook)
	absIn := filepath.Join(ws, "hello.txt")

	cases := []struct {
		name    string
		tool    string
		in      string
		wantBlk bool
		wantIn  string // substring expected in the rewritten input ("" = no rewrite)
	}{
		{"read abs inside", "Read", `{"file_path":"` + filepath.ToSlash(absIn) + `"}`, false, ""},
		{"read relative rewritten", "Read", `{"file_path":"hello.txt"}`, false, filepath.ToSlash(absIn)},
		{"read relative escape blocked", "Read", `{"file_path":"../escape.txt"}`, true, ""},
		{"write relative rewritten", "Write", `{"file_path":"sub/x.go","content":"x"}`, false, filepath.ToSlash(filepath.Join(ws, "sub", "x.go"))},
		{"write foreign abs blocked", "Write", `{"file_path":"C:\\Windows\\system32\\x.dll","content":"x"}`, true, ""},
		{"ls empty pinned", "LS", `{}`, false, filepath.ToSlash(ws)},
		{"grep relative pinned", "Grep", `{"pattern":"func"}`, false, filepath.ToSlash(ws)},
		{"bash not path-guarded", "Bash", `{"command":"go test ./..."}`, false, ""},
	}
	for _, c := range cases {
		blk, msg, updated := wh.PreToolUse(context.Background(), c.tool, json.RawMessage(c.in))
		if blk != c.wantBlk {
			t.Errorf("%s: block=%v want %v (%s)", c.name, blk, c.wantBlk, msg)
			continue
		}
		if blk || c.wantIn == "" {
			continue
		}
		var m map[string]any
		if err := json.Unmarshal(updated, &m); err != nil {
			t.Errorf("%s: rewritten input not JSON: %v", c.name, err)
			continue
		}
		found := false
		for _, v := range m {
			if s, ok := v.(string); ok && filepath.Clean(s) == filepath.Clean(c.wantIn) {
				found = true
			}
		}
		if !found {
			t.Errorf("%s: rewritten input %q lacks %q", c.name, updated, c.wantIn)
		}
	}
}

func TestWorkspaceBashPinnedToWorkspace(t *testing.T) {
	ws := t.TempDir()
	bash := workspaceBashTool(ws)
	cmd := "(Get-Location).Path"
	if runtime.GOOS != "windows" {
		cmd = "pwd"
	}
	in, _ := json.Marshal(map[string]any{"command": cmd})
	res, err := bash.Call(context.Background(), in, &tool.ToolContext{})
	if err != nil {
		t.Fatal(err)
	}
	out := res.Flatten()
	if !strings.Contains(filepath.ToSlash(out), filepath.ToSlash(filepath.Clean(ws))) {
		t.Fatalf("bash cwd = %q, want workspace %q", out, ws)
	}
}

func TestWorkspaceBashBlocksDestructive(t *testing.T) {
	bash := workspaceBashTool(t.TempDir())
	in, _ := json.Marshal(map[string]any{"command": "rm -rf /"})
	res, _ := bash.Call(context.Background(), in, &tool.ToolContext{})
	if !strings.Contains(res.Flatten(), "REFUSED") {
		t.Fatalf("destructive command not refused: %q", res.Flatten())
	}
}
