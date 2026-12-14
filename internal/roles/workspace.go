package roles

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/Autumn-27/norma/harness"
	"github.com/Autumn-27/norma/llm"
)

// workspaceHook confines the file tools to the task workspace (ARTEX
// os.Root-confined file tools learning, enforced here as a PreToolUse hook —
// ARTEX enforces policy in hooks + the DB layer, not the permission
// pipeline). Bash is operator-trusted in v1: builds and tests must run, and
// static command analysis is not a security boundary; the documented
// containment for untrusted repos is the sandboxed runner (a later layer).
type workspaceHook struct {
	root    string
	absRoot string
}

// NewWorkspaceHook builds the confinement hook for root (must exist).
func NewWorkspaceHook(root string) (harness.HookRunner, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	return &workspaceHook{root: root, absRoot: abs}, nil
}

var pathTools = map[string][]string{
	"Read":      {"file_path"},
	"Write":     {"file_path"},
	"Edit":      {"file_path"},
	"MultiEdit": {"file_path"},
	"LS":        {"path"},
	"Glob":      {"path"},
	"Grep":      {"path"},
}

func (h *workspaceHook) PreToolUse(ctx context.Context, name string, input []byte) (bool, string, []byte) {
	candidates, ok := pathTools[name]
	if !ok {
		return false, "", nil
	}
	var m map[string]any
	if err := json.Unmarshal(input, &m); err != nil {
		return false, "", nil // schema validation rejects malformed input upstream
	}
	changed := false
	// Readers may omit the path (LS/Glob/Grep would default to the PROCESS
	// CWD — the server's directory, not the task's): pin them to the workspace.
	if name == "LS" || name == "Glob" || name == "Grep" {
		if p, is := m["path"].(string); !is || p == "" {
			m["path"] = h.absRoot
			changed = true
		}
	}
	for _, key := range candidates {
		raw, is := m[key].(string)
		if !is || raw == "" {
			continue
		}
		// The SDK file tools resolve relative paths against the PROCESS CWD,
		// which is the server's directory. Rewrite relative paths to absolute
		// under the workspace so the guard's check and the tool's write agree.
		if !filepath.IsAbs(raw) {
			m[key] = filepath.Join(h.absRoot, raw)
			changed = true
			raw = m[key].(string)
		}
		if !h.inside(raw) {
			return true, fmt.Sprintf(
				"Blocked by workspace guard: %s(%s=%q) resolves outside the task workspace %q. Stay inside the workspace.",
				name, key, raw, h.root), nil
		}
	}
	if changed {
		b, err := json.Marshal(m)
		if err == nil {
			return false, "", b
		}
	}
	return false, "", nil
}

// inside reports whether an ABSOLUTE path stays within the workspace root
// (".." escapes and foreign roots fail). Symlink escapes are a documented v1
// gap (the sandboxed runner closes it).
func (h *workspaceHook) inside(abs string) bool {
	return pathWithin(h.absRoot, filepath.Clean(abs))
}

func pathWithin(root, abs string) bool {
	rel, err := filepath.Rel(root, abs)
	if err != nil {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func (h *workspaceHook) PostToolUse(ctx context.Context, name string, input, result []byte, isErr bool) {
}

func (h *workspaceHook) Stop(ctx context.Context, messages []llm.Message) (bool, []string, string) {
	return false, nil, ""
}
