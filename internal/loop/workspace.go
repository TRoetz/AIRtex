package loop

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// EnsureRepoDir resolves the workspace directory, creating it (and any
// missing parents) when it does not exist yet: the repo is where the agent
// works, and a goal that starts a new project should not be blocked by the
// workspace not existing. A path that exists but is not a directory is still
// an error. Returns the absolute path.
func EnsureRepoDir(p string) (string, error) {
	abs, err := filepath.Abs(p)
	if err != nil {
		return "", err
	}
	if st, err := os.Stat(abs); err == nil {
		if !st.IsDir() {
			return "", fmt.Errorf("%s is not a directory", p)
		}
		return abs, nil
	} else if !errors.Is(err, fs.ErrNotExist) {
		return "", err
	}
	if err := os.MkdirAll(abs, 0o755); err != nil {
		return "", fmt.Errorf("create workspace %s: %w", p, err)
	}
	return abs, nil
}
