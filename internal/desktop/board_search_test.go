package desktop

import (
	"testing"

	"github.com/IrishBruse/agent-board/internal/board"
	"github.com/IrishBruse/agent-board/internal/project"
	"github.com/IrishBruse/agent-board/internal/syncboard"
	"github.com/egoist/mygo/ui"
)

func testBoardView(t *testing.T, store *StoreSwitch) *ui.Tester {
	t.Helper()
	ws := ui.NewSignal[*syncboard.Dir](nil)
	title := ui.NewSignal("agent-board")
	active := ui.NewSignal("id")
	projects := ui.NewSignalFunc([]project.Meta{
		{ID: "id", Name: "agent-board", Root: "/tmp/agent-board"},
		{ID: "other", Name: "other-repo", Root: "/tmp/other"},
	}, ProjectMetaEqual)
	view := BoardView(
		store, ws, title, active, projects,
		func(string) {},
		func() {},
		func() error { return nil },
		func() (ProjectSettings, error) { return ProjectSettings{}, nil },
		func(string, string) error { return nil },
		func() error { return nil },
		func(func()) {},
	)
	return ui.NewTester(view, 1440, 920)
}

func TestBoardSearchShortcutAndFilter(t *testing.T) {
	store := NewStoreSwitch(board.NewMemoryStore())
	visible, err := store.Create("Visible task", board.ToDo)
	if err != nil {
		t.Fatal(err)
	}
	archived, err := store.Create("Zebra archived findme", board.Done)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.SetArchived(archived.Key, true); err != nil {
		t.Fatal(err)
	}

	tt := testBoardView(t, store)
	tt.Frame()
	if _, ok := tt.Find(archived.Title); ok {
		t.Fatal("archived card visible before search")
	}

	tt.Key(ui.Cmd, ui.KeyK)
	if !tt.Focused("Search board") {
		t.Fatal("Ctrl/Cmd+K did not focus search")
	}
	tt.Type("findme")
	tt.Frame()
	if _, ok := tt.Find(archived.Title); !ok {
		t.Fatal("archived card should appear while searching")
	}
	if _, ok := tt.Find(visible.Title); ok {
		t.Fatal("non-matching card should be hidden")
	}

	if got := tt.Untracked(); len(got) != 0 {
		t.Fatalf("untracked reads: %v", got)
	}
	if got := tt.StaticEffects(); len(got) != 0 {
		t.Fatalf("static effects: %v", got)
	}
}

func TestBoardSearchOpensWorkItem(t *testing.T) {
	store := NewStoreSwitch(board.NewMemoryStore())
	item, err := store.Create("Palette pick target", board.InProgress)
	if err != nil {
		t.Fatal(err)
	}

	tt := testBoardView(t, store)
	tt.Frame()
	tt.Focus("Search board")
	tt.Type("Palette")
	tt.Frame()
	if err := tt.Click("Work item " + item.Key); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText(item.Title) {
		t.Fatal("ticket dialog did not open for chosen item")
	}

	if got := tt.Untracked(); len(got) != 0 {
		t.Fatalf("untracked reads: %v", got)
	}
	if got := tt.StaticEffects(); len(got) != 0 {
		t.Fatalf("static effects: %v", got)
	}
}
