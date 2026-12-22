package syncboard_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	_ "github.com/IrishBruse/agent-board/internal/syncboard/file"

	"github.com/IrishBruse/agent-board/internal/syncboard"
)

func TestPushBlocksCreateUntilConfirmed(t *testing.T) {
	dir := t.TempDir()
	remote := filepath.Join(dir, "remote.jsonsnap")
	ws, err := syncboard.Open(filepath.Join(dir, "ws"))
	if err != nil {
		t.Fatal(err)
	}
	up := syncboard.Snapshot{Cards: []syncboard.Card{{Key: "SCRUM-1", Title: "A", Status: "To Do"}}}
	if err := writeJSON(remote, up); err != nil {
		t.Fatal(err)
	}
	if err := ws.SaveRemote(syncboard.RemoteConfig{Type: "file", Path: remote}); err != nil {
		t.Fatal(err)
	}
	if _, err := ws.Fetch(); err != nil {
		t.Fatal(err)
	}
	if err := ws.Pull(); err != nil {
		t.Fatal(err)
	}
	if _, err := ws.AddLocalCard("Cannot undo", "To Do"); err != nil {
		t.Fatal(err)
	}
	if _, err := ws.Push(false); err == nil {
		t.Fatal("expected push to block create")
	}
	changes, err := ws.Push(true)
	if err != nil {
		t.Fatal(err)
	}
	if !syncboard.HasIrreversible(changes) {
		t.Fatal("expected irreversible create in applied plan")
	}
}

func writeJSON(path string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), 0o644)
}