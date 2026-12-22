package project

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func testDataDir(t *testing.T) {
	t.Helper()
	base := t.TempDir()
	t.Setenv("XDG_DATA_HOME", base)
}

func TestSaveSettingsWritesRepoFile(t *testing.T) {
	testDataDir(t)
	root := t.TempDir()
	git := filepath.Join(root, ".git")
	if err := os.Mkdir(git, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, ".agent-board", "tickets"), 0o755); err != nil {
		t.Fatal(err)
	}
	p, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := p.SaveSettings("My Board", "MY"); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(root, ".agent-board", RepoProjectJSON))
	if err != nil {
		t.Fatal(err)
	}
	var rf repoFile
	if err := json.Unmarshal(b, &rf); err != nil {
		t.Fatal(err)
	}
	if rf.Name != "My Board" || rf.KeyPrefix != "MY" {
		t.Fatalf("repo file %#v", rf)
	}
}

func TestOpenMergesRepoFile(t *testing.T) {
	testDataDir(t)
	root := t.TempDir()
	git := filepath.Join(root, ".git")
	if err := os.Mkdir(git, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, ".agent-board", "tickets"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, ".agent-board"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := writeJSON(filepath.Join(root, ".agent-board", RepoProjectJSON), repoFile{Name: "From Repo", KeyPrefix: "FR"}); err != nil {
		t.Fatal(err)
	}
	p, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	if p.Name != "From Repo" || p.KeyPrefix != "FR" {
		t.Fatalf("meta name=%q prefix=%q", p.Name, p.KeyPrefix)
	}
}
