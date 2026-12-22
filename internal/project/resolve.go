package project

import (
	"os"
	"path/filepath"
)

// ResolveRoot finds the git repo root for start, or start itself when no
// .git is found walking toward /.
func ResolveRoot(start string) (string, error) {
	if start == "" {
		var err error
		start, err = os.Getwd()
		if err != nil {
			return "", err
		}
	}
	abs, err := filepath.Abs(start)
	if err != nil {
		return "", err
	}
	dir := abs
	for {
		git := filepath.Join(dir, ".git")
		if st, err := os.Stat(git); err == nil {
			root := dir
			if st.IsDir() {
				return canonical(root)
			}
			// worktree .git file
			return canonical(root)
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return canonical(abs)
		}
		dir = parent
	}
}

func canonical(path string) (string, error) {
	path, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", err
	}
	return filepath.Abs(path)
}
