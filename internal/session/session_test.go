package session

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func testStateDir(t *testing.T) {
	t.Helper()
	t.Setenv("XDG_STATE_HOME", t.TempDir())
}

func TestLastProjectIDRoundTrip(t *testing.T) {
	testStateDir(t)
	if err := SetLastProjectID("abc123"); err != nil {
		t.Fatal(err)
	}
	got, err := LastProjectID()
	if err != nil {
		t.Fatal(err)
	}
	if got != "abc123" {
		t.Fatalf("got %q", got)
	}
}

func TestLastProjectIDUnset(t *testing.T) {
	testStateDir(t)
	got, err := LastProjectID()
	if err != nil {
		t.Fatal(err)
	}
	if got != "" {
		t.Fatalf("got %q", got)
	}
}

func TestSetLastProjectIDOverwrites(t *testing.T) {
	testStateDir(t)
	if err := SetLastProjectID("first"); err != nil {
		t.Fatal(err)
	}
	if err := SetLastProjectID("second"); err != nil {
		t.Fatal(err)
	}
	got, err := LastProjectID()
	if err != nil {
		t.Fatal(err)
	}
	if got != "second" {
		t.Fatalf("got %q", got)
	}
	dir := os.Getenv("XDG_STATE_HOME")
	b, err := os.ReadFile(filepath.Join(dir, "agent-board", sessionFile))
	if err != nil {
		t.Fatal(err)
	}
	var f file
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	if f.LastProjectID != "second" {
		t.Fatalf("file %q", f.LastProjectID)
	}
}
