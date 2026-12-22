package desktop

import (
	"testing"

	"github.com/IrishBruse/agent-board/internal/board"
	"github.com/IrishBruse/agent-board/internal/project"
	"github.com/IrishBruse/agent-board/internal/syncboard"
	"github.com/egoist/mygo/ui"
)

func TestSidebarSplitDrag(t *testing.T) {
	store := NewStoreSwitch(board.NewMemoryStore())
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
	div, ok := tt.AccessByRole(ui.RoleSplitter, "Divider")
	if !ok {
		t.Fatal("missing sidebar divider")
	}
	if div.Now != float64(sidebarDefaultWidth) {
		t.Fatalf("start width %v", div.Now)
	}
	y := div.Bounds.Y + div.Bounds.H/2
	tt.Drag(ui.Point{X: float32(div.Now) + 0.5, Y: y}, ui.Point{X: 328.5, Y: y})
	tt.Frame()
	div, ok = tt.AccessByRole(ui.RoleSplitter, "Divider")
	if !ok {
		t.Fatal("missing sidebar divider after drag")
	}
	if div.Now != 328 {
		t.Fatalf("dragged width %v", div.Now)
	}
	if got := tt.Untracked(); len(got) != 0 {
		t.Fatalf("untracked reads: %v", got)
	}
	if got := tt.StaticEffects(); len(got) != 0 {
		t.Fatalf("static effects: %v", got)
	}
}
