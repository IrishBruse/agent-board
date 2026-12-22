package file

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/IrishBruse/agent-board/internal/syncboard"
)

func TestFetchMissingFileIsEmpty(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "missing.json")
	snap, err := (remote{}).Fetch(syncboard.RemoteConfig{Type: "file", Path: path})
	if err != nil {
		t.Fatal(err)
	}
	if len(snap.Cards) != 0 {
		t.Fatalf("expected empty snapshot, got %d cards", len(snap.Cards))
	}
}

func TestFetchPullPushRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "board.json")
	if err := os.WriteFile(path, []byte(`{
  "cards": [
    {"key": "DEMO-1", "title": "From file", "status": "To Do"}
  ]
}`+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := remote{}
	cfg, err := r.BuildConfig(map[string]string{"path": path})
	if err != nil {
		t.Fatal(err)
	}
	snap, err := r.Fetch(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if len(snap.Cards) != 1 || snap.Cards[0].Key != "DEMO-1" {
		t.Fatalf("unexpected fetch: %+v", snap.Cards)
	}
	snap.Cards[0].Status = "Done"
	out, err := r.Push(cfg, nil, snap)
	if err != nil {
		t.Fatal(err)
	}
	if out.Cards[0].Status != "Done" {
		t.Fatal("push did not return updated status")
	}
	again, err := r.Fetch(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if again.Cards[0].Status != "Done" {
		t.Fatal("disk snapshot was not updated")
	}
}