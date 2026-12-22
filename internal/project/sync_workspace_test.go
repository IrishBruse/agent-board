package project

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/IrishBruse/agent-board/internal/syncboard"
)

func initGitRepo(t *testing.T, root string) {
	t.Helper()
	if err := os.Mkdir(filepath.Join(root, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
}

func TestOpenSyncWorkspaceMigratesRepoRemote(t *testing.T) {
	testDataDir(t)
	root := t.TempDir()
	initGitRepo(t, root)
	p, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	repoWS := filepath.Join(root, syncboard.WorkspaceDir)
	if err := os.MkdirAll(repoWS, 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := syncboard.RemoteConfig{Type: "file", Path: "/tmp/snap.json"}
	b, _ := json.Marshal(cfg)
	if err := os.WriteFile(filepath.Join(repoWS, "remote.json"), b, 0o644); err != nil {
		t.Fatal(err)
	}
	ws, err := OpenSyncWorkspace(p)
	if err != nil {
		t.Fatal(err)
	}
	if ws.Root != p.dir {
		t.Fatalf("root %q want %q", ws.Root, p.dir)
	}
	if !ws.HasRemote() {
		t.Fatal("expected remote in XDG dir")
	}
	if _, err := os.Stat(filepath.Join(repoWS, "remote.json")); !os.IsNotExist(err) {
		t.Fatalf("repo remote.json should be removed after migrate: %v", err)
	}
}

func TestOpenSyncWorkspaceKeepsXDGMremoteOverRepo(t *testing.T) {
	testDataDir(t)
	root := t.TempDir()
	initGitRepo(t, root)
	p, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	xdgCfg := syncboard.RemoteConfig{Type: "file", Path: "/xdg/board.json"}
	repoCfg := syncboard.RemoteConfig{Type: "file", Path: "/repo/board.json"}
	if err := writeJSON(filepath.Join(p.dir, "remote.json"), xdgCfg); err != nil {
		t.Fatal(err)
	}
	repoWS := filepath.Join(root, syncboard.WorkspaceDir)
	if err := os.MkdirAll(repoWS, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := writeJSON(filepath.Join(repoWS, "remote.json"), repoCfg); err != nil {
		t.Fatal(err)
	}
	ws, err := OpenSyncWorkspace(p)
	if err != nil {
		t.Fatal(err)
	}
	got, err := ws.LoadRemote()
	if err != nil {
		t.Fatal(err)
	}
	if got.Path != xdgCfg.Path {
		t.Fatalf("remote path %q want %q", got.Path, xdgCfg.Path)
	}
}

func TestProjectsKeepSeparateSyncDirs(t *testing.T) {
	testDataDir(t)
	rootA := t.TempDir()
	rootB := t.TempDir()
	initGitRepo(t, rootA)
	initGitRepo(t, rootB)
	pA, err := Open(rootA)
	if err != nil {
		t.Fatal(err)
	}
	pB, err := Open(rootB)
	if err != nil {
		t.Fatal(err)
	}
	wsA, err := OpenSyncWorkspace(pA)
	if err != nil {
		t.Fatal(err)
	}
	if err := wsA.SaveRemote(syncboard.RemoteConfig{Type: "file", Path: "/a.json"}); err != nil {
		t.Fatal(err)
	}
	wsB, err := OpenSyncWorkspace(pB)
	if err != nil {
		t.Fatal(err)
	}
	if wsB.HasRemote() {
		t.Fatal("project B should not see project A remote")
	}
	if err := wsB.SaveRemote(syncboard.RemoteConfig{Type: "file", Path: "/b.json"}); err != nil {
		t.Fatal(err)
	}
	againA, err := OpenSyncWorkspace(pA)
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := againA.LoadRemote()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Path != "/a.json" {
		t.Fatalf("project A remote %q", cfg.Path)
	}
}
