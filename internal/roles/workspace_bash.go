package roles

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/Autumn-27/norma/tool"
)

// workspaceBashTool is the worker's Bash: identical to the SDK's Bash tool
// except the command's working directory is FIXED to the task workspace.
// The SDK's Bash inherits the host process CWD (the server's directory),
// which would let a worker build/test the wrong repository — the workspace
// is the task's boundary, so the shell starts inside it.
func workspaceBashTool(root string) tool.CoreTool {
	return tool.Build(tool.Spec{
		Name: "Bash",
		Description: "Executes a shell command with the working directory fixed to the task workspace. " +
			"Use for running tests, builds, and package managers. Combined stdout+stderr is returned.",
		Schema: obj(map[string]any{
			"command":    str("the shell command to execute"),
			"timeout_ms": integer("optional timeout in milliseconds (default 120000, max 600000)"),
		}, "command"),
		ReadOnly:   alwaysFalse,
		Concurrent: alwaysFalse,
		Run: func(ctx context.Context, in json.RawMessage, tc *tool.ToolContext) (tool.Result, error) {
			var args struct {
				Command   string `json:"command"`
				TimeoutMS int    `json:"timeout_ms"`
			}
			if err := decode(in, &args); err != nil {
				return toolErrf("%v", err), nil
			}
			if strings.TrimSpace(args.Command) == "" {
				return toolErrf("command is required"), nil
			}
			if blockedBySafety(args.Command) {
				return toolErrf("REFUSED: command matches an irreversibly destructive pattern"), nil
			}
			timeout := 120 * time.Second
			if args.TimeoutMS > 0 {
				timeout = time.Duration(args.TimeoutMS) * time.Millisecond
				if timeout > 600*time.Second {
					timeout = 600 * time.Second
				}
			}
			cctx, cancel := context.WithTimeout(ctx, timeout)
			defer cancel()
			shell, flags := shellForOS()
			cmd := exec.CommandContext(cctx, shell, append(flags, args.Command)...)
			cmd.Dir = root
			out, err := cmd.CombinedOutput()
			text := capOutputText(string(out))
			if cctx.Err() == context.DeadlineExceeded {
				return toolErrf("command timed out after %s\n%s", timeout, text), nil
			}
			if err != nil {
				return toolErrf("%s\n[exit error: %v]", text, err), nil
			}
			return tool.Text(text), nil
		},
	})
}

// shellForOS mirrors the SDK's shell choice: PowerShell (non-interactive,
// no profile) on Windows, bash elsewhere.
func shellForOS() (string, []string) {
	if runtime.GOOS == "windows" {
		return "powershell", []string{"-NoProfile", "-NonInteractive", "-Command"}
	}
	return "bash", []string{"-c"}
}

// destructivePatterns are the irreversibly dangerous commands refused before
// execution (a minimal port of the SDK's catastrophicBash guard).
var destructivePatterns = []string{
	"rm -rf /", "rm -rf /*", "mkfs", "dd if=", ":(){", "format c:",
	"Remove-Item -Recurse -Force C:\\", "Remove-Item -Recurse -Force /",
}

func blockedBySafety(command string) bool {
	lc := strings.ToLower(command)
	for _, p := range destructivePatterns {
		if strings.Contains(lc, strings.ToLower(p)) {
			return true
		}
	}
	return false
}

// capOutputText keeps tool output bounded (head + tail) so a verbose test
// run cannot blow the context window.
func capOutputText(s string) string {
	const max = 20000
	if len(s) <= max {
		return s
	}
	head := s[:max/2]
	tail := s[len(s)-max/2:]
	return fmt.Sprintf("%s\n\n...[%d bytes truncated]...\n\n%s", head, len(s)-max, tail)
}
