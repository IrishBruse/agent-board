package command

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IrishBruse/agent-board/internal/project"
	"github.com/IrishBruse/agent-board/internal/syncboard"
)

func TestSyncInitFromRepoSubdirectory(t *testing.T) {
	base := t.TempDir()
	t.Setenv("XDG_DATA_HOME", base)
	root := filepath.Join(base, "repo")
	sub := filepath.Join(root, "pkg", "nested")
	for _, d := range []string{filepath.Join(root, ".git"), sub} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	prev, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(sub); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(prev) })

	var out bytes.Buffer
	if err := runSync([]string{"init", "file", "/tmp/board.json"}, &out); err != nil {
		t.Fatal(err)
	}
	p, err := project.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	ws, err := project.OpenSyncWorkspace(p)
	if err != nil {
		t.Fatal(err)
	}
	if !ws.HasRemote() {
		t.Fatal("remote missing in project sync dir")
	}
	if strings.Contains(out.String(), syncboard.WorkspaceDir+"/remote.json") {
		t.Fatalf("should not write repo-relative path: %s", out.String())
	}
	want := filepath.Join(ws.Root, "remote.json")
	if !strings.Contains(out.String(), want) {
		t.Fatalf("output %q want path %q", out.String(), want)
	}
	if _, err := os.Stat(filepath.Join(root, syncboard.WorkspaceDir, "remote.json")); !os.IsNotExist(err) {
		t.Fatalf("repo should not have remote.json: %v", err)
	}
}

func TestSyncStatusUsesProjectSyncDir(t *testing.T) {
	base := t.TempDir()
	t.Setenv("XDG_DATA_HOME", base)
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	p, err := project.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	ws, err := project.OpenSyncWorkspace(p)
	if err != nil {
		t.Fatal(err)
	}
	up := syncboard.Snapshot{Cards: []syncboard.Card{{Key: "T-1", Title: "Only upstream", Status: "To Do"}}}
	work := syncboard.Snapshot{Cards: []syncboard.Card{{Key: "T-1", Title: "Changed", Status: "Done"}}}
	if err := ws.SaveRemote(syncboard.RemoteConfig{Type: "file", Path: "/x.json"}); err != nil {
		t.Fatal(err)
	}
	if err := ws.SaveUpstream(up); err != nil {
		t.Fatal(err)
	}
	if err := ws.SaveWorking(work); err != nil {
		t.Fatal(err)
	}

	if err := os.Chdir(root); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := runSync([]string{"status"}, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "retitle") && !strings.Contains(out.String(), "transition") {
		t.Fatalf("expected plan rows: %s", out.String())
	}
}
