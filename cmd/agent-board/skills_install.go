package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const embeddedSkillDir = "cmd/agent-board/skills/core"

func runInstallSkills(args []string) error {
	start := "."
	if len(args) > 0 {
		start = args[0]
	}
	if len(args) > 1 {
		return fmt.Errorf("usage: agent-board skills install [dir]")
	}
	root, err := agentBoardRepoRoot(start)
	if err != nil {
		return err
	}
	skillSrc := filepath.Join(root, filepath.FromSlash(embeddedSkillDir))
	if st, err := os.Stat(skillSrc); err != nil || !st.IsDir() {
		return fmt.Errorf("embedded skill missing at %s (run from the agent-board repository)", skillSrc)
	}
	agents := filepath.Join(root, ".agents", "skills")
	if err := os.MkdirAll(agents, 0o755); err != nil {
		return err
	}
	link := filepath.Join(agents, "agent-board")
	rel, err := filepath.Rel(filepath.Dir(link), skillSrc)
	if err != nil {
		return err
	}
	if err := os.RemoveAll(link); err != nil {
		return err
	}
	if err := os.Symlink(rel, link); err != nil {
		return err
	}
	_, _ = fmt.Fprintf(os.Stderr, "Linked %s -> %s\n", link, rel)
	return nil
}

func agentBoardRepoRoot(start string) (string, error) {
	dir, err := filepath.Abs(start)
	if err != nil {
		return "", err
	}
	for {
		modPath := filepath.Join(dir, "go.mod")
		b, err := os.ReadFile(modPath)
		if err == nil && strings.Contains(string(b), "module github.com/IrishBruse/agent-board") {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("agent-board repository not found (no go.mod with module github.com/IrishBruse/agent-board above %s)", start)
		}
		dir = parent
	}
}