package desktop

import (
	"testing"

	"github.com/IrishBruse/agent-board/internal/board"
	"github.com/IrishBruse/agent-board/internal/project"
	"github.com/IrishBruse/agent-board/internal/syncboard"
	"github.com/egoist/mygo/ui"
)

func TestDoneColumnMenuArchivesAllDoneCards(t *testing.T) {
	store := NewStoreSwitch(board.NewMarkdownStore(t.TempDir(), "AGENT"))
	todo, err := store.Create("Keep this open", board.ToDo)
	if err != nil {
		t.Fatal(err)
	}
	first, err := store.Create("First done card", board.Done)
	if err != nil {
		t.Fatal(err)
	}
	second, err := store.Create("Second done card", board.Done)
	if err != nil {
		t.Fatal(err)
	}

	ws := ui.NewSignal[*syncboard.Dir](nil)
	title := ui.NewSignal("agent-board")
	active := ui.NewSignal("id")
	projects := ui.NewSignalFunc([]project.Meta{
		{ID: "id", Name: "agent-board", Root: "/tmp/agent-board"},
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
	tt := ui.NewTester(view, 1760, 920)
	tt.Frame()
	if _, ok := tt.Find(first.Title); !ok {
		t.Fatal("done card missing before archive")
	}
	if err := tt.Click("Done column menu"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("Archive all"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if _, ok := tt.Find(first.Title); ok {
		t.Fatal("first done card still on the board")
	}
	if _, ok := tt.Find(second.Title); ok {
		t.Fatal("second done card still on the board")
	}
	if _, ok := tt.Find(todo.Title); !ok {
		t.Fatal("to do card should stay on the board")
	}
	got, err := store.Get(first.Key)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Archived {
		t.Fatal("first done card should be archived")
	}
	got, err = store.Get(second.Key)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Archived {
		t.Fatal("second done card should be archived")
	}
	got, err = store.Get(todo.Key)
	if err != nil {
		t.Fatal(err)
	}
	if got.Archived {
		t.Fatal("to do card should stay active")
	}

	if got := tt.Untracked(); len(got) != 0 {
		t.Fatalf("untracked reads: %v", got)
	}
	if got := tt.StaticEffects(); len(got) != 0 {
		t.Fatalf("static effects: %v", got)
	}
}
