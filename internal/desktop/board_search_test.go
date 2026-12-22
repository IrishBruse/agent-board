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

func TestHeaderSearchCenteredBetweenEnds(t *testing.T) {
	store := NewStoreSwitch(board.NewMemoryStore())
	tt := testBoardView(t, store)
	tt.Frame()

	settings, ok := tt.Find("Project settings")
	if !ok {
		t.Fatal("missing project settings")
	}
	search, ok := tt.Find("Header search")
	if !ok {
		t.Fatal("missing header search")
	}
	pull, ok := tt.Find("Pull")
	if !ok {
		t.Fatal("missing Pull")
	}
	add, ok := tt.Find("Add work item")
	if !ok {
		t.Fatal("missing Add work item")
	}

	headerLeft := float32(sidebarDefaultWidth)
	headerRight := float32(1440)
	headerCenter := (headerLeft + headerRight) / 2
	searchCenter := search.X + search.W/2
	if diff := searchCenter - headerCenter; diff > 12 || diff < -12 {
		t.Fatalf("search center %.1f, header center %.1f", searchCenter, headerCenter)
	}
	if search.X-(settings.X+settings.W) < 24 || pull.X-(search.X+search.W) < 24 {
		t.Fatalf("search should keep a gap from both sides: search %+v settings %+v pull %+v", search, settings, pull)
	}
	if add.X+add.W < 1400 {
		t.Fatalf("Add work item should sit at the right end, right edge %.1f", add.X+add.W)
	}
	if settings.X > headerLeft+220 {
		t.Fatalf("project settings should stay on the left end, x %.1f", settings.X)
	}

	if got := tt.Untracked(); len(got) != 0 {
		t.Fatalf("untracked reads: %v", got)
	}
	if got := tt.StaticEffects(); len(got) != 0 {
		t.Fatalf("static effects: %v", got)
	}
}
