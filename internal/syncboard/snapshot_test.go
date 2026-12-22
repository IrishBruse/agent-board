package syncboard

import (
	"path/filepath"
	"testing"
)

func TestDiffMarksCreateIrreversible(t *testing.T) {
	up := Snapshot{Cards: []Card{{Key: "SCRUM-1", Title: "A", Status: "To Do"}}}
	work := Snapshot{Cards: []Card{
		{Key: "SCRUM-1", Title: "A", Status: "Done"},
		{Key: "local/ab", Title: "New", Status: "To Do", Local: true},
	}}
	changes := Diff(up, work)
	if len(changes) != 2 {
		t.Fatalf("got %d changes", len(changes))
	}
	if changes[0].Action != "transition" || changes[0].Irreversible {
		t.Fatalf("transition: %+v", changes[0])
	}
	if changes[1].Action != "create" || !changes[1].Irreversible {
		t.Fatalf("create: %+v", changes[1])
	}
}

func TestPushBlocksCreateUntilConfirmed(t *testing.T) {
	dir := t.TempDir()
	remote := filepath.Join(dir, "remote.jsonsnap")
	ws, err := Open(filepath.Join(dir, "ws"))
	if err != nil {
		t.Fatal(err)
	}
	up := Snapshot{Cards: []Card{{Key: "SCRUM-1", Title: "A", Status: "To Do"}}}
	if err := writeJSON(remote, up); err != nil {
		t.Fatal(err)
	}
	if err := ws.SaveRemote(RemoteConfig{Type: "file", Path: remote}); err != nil {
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
	if !HasIrreversible(changes) {
		t.Fatal("expected irreversible create in applied plan")
	}
}
