package app

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/IrishBruse/agent-board/internal/project"
	"github.com/IrishBruse/agent-board/internal/session"
)

func testXDG(t *testing.T) {
	t.Helper()
	base := t.TempDir()
	t.Setenv("XDG_DATA_HOME", base)
	t.Setenv("XDG_STATE_HOME", base)
}

func TestDesktopLaunchProjectIDRestoresLast(t *testing.T) {
	testXDG(t)
	root := t.TempDir()
	git := filepath.Join(root, ".git")
	if err := os.Mkdir(git, 0o755); err != nil {
		t.Fatal(err)
	}
	p, err := project.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := session.SetLastProjectID(p.ID); err != nil {
		t.Fatal(err)
	}
	got, err := DesktopLaunchProjectID()
	if err != nil {
		t.Fatal(err)
	}
	if got != p.ID {
		t.Fatalf("got %q want %q", got, p.ID)
	}
}

func TestDesktopLaunchProjectIDMissingLastShowsList(t *testing.T) {
	testXDG(t)
	got, err := DesktopLaunchProjectID()
	if err != nil {
		t.Fatal(err)
	}
	if got != "" {
		t.Fatalf("got %q", got)
	}
}

func TestDesktopLaunchProjectIDStaleLastShowsList(t *testing.T) {
	testXDG(t)
	if err := session.SetLastProjectID("removed-project-id"); err != nil {
		t.Fatal(err)
	}
	got, err := DesktopLaunchProjectID()
	if err != nil {
		t.Fatal(err)
	}
	if got != "" {
		t.Fatalf("got %q", got)
	}
}

func TestOpenBoardDesktopListWhenNoSession(t *testing.T) {
	testXDG(t)
	store, ws, p, err := openBoardDesktop()
	if err != nil {
		t.Fatal(err)
	}
	if p != nil || ws != nil {
		t.Fatalf("project %v ws %v", p, ws)
	}
	if store == nil {
		t.Fatal("missing store switch")
	}
}

func TestOpenBoardDesktopOpensLastProject(t *testing.T) {
	testXDG(t)
	root := t.TempDir()
	git := filepath.Join(root, ".git")
	if err := os.Mkdir(git, 0o755); err != nil {
		t.Fatal(err)
	}
	p, err := project.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := session.SetLastProjectID(p.ID); err != nil {
		t.Fatal(err)
	}
	store, ws, opened, err := openBoardDesktop()
	if err != nil {
		t.Fatal(err)
	}
	if opened == nil || opened.ID != p.ID {
		t.Fatalf("opened %+v", opened)
	}
	if ws == nil {
		t.Fatal("missing workspace")
	}
	if store == nil {
		t.Fatal("missing store")
	}
}
