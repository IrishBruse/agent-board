package app

import (
	"github.com/IrishBruse/agent-board/internal/board"
	"github.com/IrishBruse/agent-board/internal/desktop"
	"github.com/IrishBruse/agent-board/internal/project"
	"github.com/IrishBruse/agent-board/internal/syncboard"
)

// openBoardAt resolves start to a repo root (empty uses the process cwd) and
// opens that project's board store.
func openBoardAt(start string) (*desktop.StoreSwitch, *syncboard.Dir, *project.Project, error) {
	root, err := project.ResolveRoot(start)
	if err != nil {
		return desktop.NewStoreSwitch(board.NewMemoryStore()), nil, nil, nil
	}
	p, err := project.Open(root)
	if err != nil {
		return desktop.NewStoreSwitch(board.NewMemoryStore()), nil, nil, err
	}
	return openProjectBoard(p)
}

// storeForForwardedCommand picks the board store for a CLI command forwarded
// from another process. When workingDir resolves to the project currently
// shown in the desktop UI, the live store is returned so the view can refresh.
// Otherwise a separate store for the caller's project is opened so the visible
// board is not mutated.
func storeForForwardedCommand(workingDir string, ui *desktop.StoreSwitch, shownProjectID string) (board.Store, bool, error) {
	_, _, caller, err := openBoardAt(workingDir)
	if err != nil {
		return nil, false, err
	}
	if caller == nil {
		return board.NewMemoryStore(), false, nil
	}
	if caller.ID != "" && caller.ID == shownProjectID {
		return ui, true, nil
	}
	inner, err := boardStoreForProject(caller)
	if err != nil {
		return nil, false, err
	}
	return desktop.NewStoreSwitch(inner), false, nil
}

func boardStoreForProject(p *project.Project) (board.Store, error) {
	ws, err := project.OpenSyncWorkspace(p)
	if err != nil {
		return nil, err
	}
	return loadBoardStore(p, ws)
}
