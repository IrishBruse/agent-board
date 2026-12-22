package desktop

import (
	"testing"

	"github.com/IrishBruse/agent-board/internal/board"
	"github.com/IrishBruse/agent-board/internal/project"
	"github.com/IrishBruse/agent-board/internal/syncboard"
	"github.com/egoist/mygo/ui"
)

func TestBoardReloadsAfterStoreChange(t *testing.T) {
	inner := board.NewMemoryStore()
	item, err := inner.Create("Reload from CLI", board.ToDo)
	if err != nil {
		t.Fatal(err)
	}
	store := NewStoreSwitch(inner)
	ws := ui.NewSignal[*syncboard.Dir](nil)
	title := ui.NewSignal("agent-board")
	active := ui.NewSignal("id")
	projects := ui.NewSignalFunc([]project.Meta{{ID: "id", Name: "agent-board", Root: "/tmp"}}, ProjectMetaEqual)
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
	tt := ui.NewTester(view, 1440, 920)
	tt.Frame()
	if _, ok := tt.Find(item.Title); !ok {
		t.Fatal("card missing before store change")
	}
	if err := store.SetArchived(item.Key, true); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if _, ok := tt.Find(item.Title); !ok {
		t.Fatal("card should stay until the reload timer")
	}
	tt.Advance(boardReloadEvery)
	if _, ok := tt.Find(item.Title); ok {
		t.Fatal("archived card still on the board after reload")
	}
	if got := tt.Untracked(); len(got) != 0 {
		t.Fatalf("untracked reads: %v", got)
	}
	if got := tt.StaticEffects(); len(got) != 0 {
		t.Fatalf("static effects: %v", got)
	}
}
