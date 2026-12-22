package app

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/IrishBruse/agent-board/internal/board"
)

func testDataDir(t *testing.T) string {
	t.Helper()
	base := t.TempDir()
	t.Setenv("XDG_DATA_HOME", base)
	return base
}

func gitRepoWithTickets(t *testing.T, base, name, ticketKey, title string) string {
	t.Helper()
	root := filepath.Join(base, name)
	if err := os.MkdirAll(filepath.Join(root, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	tickets := filepath.Join(root, ".agent-board", "tickets")
	if err := os.MkdirAll(tickets, 0o755); err != nil {
		t.Fatal(err)
	}
	body := "---\nkey: " + ticketKey + "\nstatus: To Do\n---\n\n# " + title + "\n"
	path := filepath.Join(tickets, ticketKey+".md")
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestOpenBoardAtUsesCallerDirectory(t *testing.T) {
	base := testDataDir(t)
	repoA := gitRepoWithTickets(t, base, "alpha", "ALPHA-1", "Alpha task")
	repoB := gitRepoWithTickets(t, base, "beta", "BETA-1", "Beta task")

	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(wd) })

	if err := os.Chdir(repoA); err != nil {
		t.Fatal(err)
	}
	storeA, _, projA, err := openBoardAt("")
	if err != nil || projA == nil {
		t.Fatalf("open A: proj=%v err=%v", projA, err)
	}
	keysA := listKeys(storeA)
	if len(keysA) != 1 || keysA[0] != "ALPHA-1" {
		t.Fatalf("repo A keys %v", keysA)
	}

	if err := os.Chdir(repoB); err != nil {
		t.Fatal(err)
	}
	storeB, _, projB, err := openBoardAt("")
	if err != nil || projB == nil {
		t.Fatalf("open B: proj=%v err=%v", projB, err)
	}
	if projA.ID == projB.ID {
		t.Fatal("expected distinct project IDs")
	}
	keysB := listKeys(storeB)
	if len(keysB) != 1 || keysB[0] != "BETA-1" {
		t.Fatalf("repo B keys %v", keysB)
	}
}

func TestRunCLIListUsesCallerDirectory(t *testing.T) {
	base := testDataDir(t)
	repoA := gitRepoWithTickets(t, base, "alpha", "ALPHA-1", "Alpha only")
	repoB := gitRepoWithTickets(t, base, "beta", "BETA-1", "Beta only")

	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(wd) })

	if err := os.Chdir(repoB); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := runCLI([]string{"list"}, &out); err != nil {
		t.Fatal(err)
	}
	text := out.String()
	if !strings.Contains(text, "BETA-1") || strings.Contains(text, "ALPHA-1") {
		t.Fatalf("list from B:\n%s", text)
	}

	if err := os.Chdir(repoA); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if err := runCLI([]string{"list"}, &out); err != nil {
		t.Fatal(err)
	}
	text = out.String()
	if !strings.Contains(text, "ALPHA-1") || strings.Contains(text, "BETA-1") {
		t.Fatalf("list from A:\n%s", text)
	}
}

func TestStoreForForwardedCommandSameProject(t *testing.T) {
	base := testDataDir(t)
	root := gitRepoWithTickets(t, base, "one", "ONE-1", "Shared")
	uiStore, _, proj, err := openBoardAt(root)
	if err != nil || proj == nil {
		t.Fatal(err)
	}
	cmdStore, same, err := storeForForwardedCommand(root, uiStore, proj.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !same {
		t.Fatal("expected same UI project")
	}
	if cmdStore != uiStore {
		t.Fatal("expected live UI store")
	}
}

func TestStoreForForwardedCommandOtherProject(t *testing.T) {
	base := testDataDir(t)
	repoA := gitRepoWithTickets(t, base, "alpha", "ALPHA-1", "On screen")
	repoB := gitRepoWithTickets(t, base, "beta", "BETA-1", "Elsewhere")
	uiStore, _, projA, err := openBoardAt(repoA)
	if err != nil || projA == nil {
		t.Fatal(err)
	}
	cmdStore, same, err := storeForForwardedCommand(repoB, uiStore, projA.ID)
	if err != nil {
		t.Fatal(err)
	}
	if same {
		t.Fatal("expected different project")
	}
	if cmdStore == uiStore {
		t.Fatal("must not mutate the visible store")
	}
	keys := listKeys(cmdStore)
	if len(keys) != 1 || keys[0] != "BETA-1" {
		t.Fatalf("caller store keys %v", keys)
	}
	if keys := listKeys(uiStore); len(keys) != 1 || keys[0] != "ALPHA-1" {
		t.Fatalf("ui store keys %v", keys)
	}
}

func TestRunForwardedCommandDoesNotRefreshOtherProject(t *testing.T) {
	base := testDataDir(t)
	repoA := gitRepoWithTickets(t, base, "alpha", "ALPHA-1", "On screen")
	repoB := gitRepoWithTickets(t, base, "beta", "BETA-1", "Elsewhere")
	uiStore, _, projA, err := openBoardAt(repoA)
	if err != nil || projA == nil {
		t.Fatal(err)
	}
	var refreshed int32
	var shown atomic.Value
	shown.Store(projA.ID)
	runForwardedCommand([]string{"list"}, repoB, uiStore, &shown, func() { atomic.AddInt32(&refreshed, 1) })
	if refreshed != 0 {
		t.Fatalf("refresh called %d times for other project", refreshed)
	}
	runForwardedCommand([]string{"list"}, repoA, uiStore, &shown, func() { atomic.AddInt32(&refreshed, 1) })
	if refreshed != 1 {
		t.Fatalf("refresh called %d times, want 1 for same project", refreshed)
	}
}

func listKeys(store board.Store) []string {
	var keys []string
	for _, it := range store.List() {
		if !it.Archived {
			keys = append(keys, it.Key)
		}
	}
	return keys
}
