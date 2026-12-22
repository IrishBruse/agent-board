package xdg

import (
	"path/filepath"
	"testing"
)

func TestDataDirDefault(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", "")
	home := t.TempDir()
	t.Setenv("HOME", home)

	dir, err := DataDir()
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(home, ".local", "share", "agent-board")
	if dir != want {
		t.Fatalf("DataDir() = %q, want %q", dir, want)
	}
}

func TestDataDirOverride(t *testing.T) {
	base := filepath.Join(t.TempDir(), "data")
	t.Setenv("XDG_DATA_HOME", base)
	t.Setenv("HOME", t.TempDir())

	dir, err := DataDir()
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(base, "agent-board")
	if dir != want {
		t.Fatalf("DataDir() = %q, want %q", dir, want)
	}
}

func TestDataDirIgnoresRelativeOverride(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", "relative")
	home := t.TempDir()
	t.Setenv("HOME", home)

	dir, err := DataDir()
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(home, ".local", "share", "agent-board")
	if dir != want {
		t.Fatalf("DataDir() = %q, want %q", dir, want)
	}
}