package app

import (
	"github.com/IrishBruse/agent-board/internal/board"
	"github.com/IrishBruse/agent-board/internal/desktop"
	"github.com/IrishBruse/agent-board/internal/project"
	"github.com/IrishBruse/agent-board/internal/session"
	"github.com/IrishBruse/agent-board/internal/syncboard"
)

// DesktopLaunchProjectID returns the project to open on desktop start, or "" to show the project list.
func DesktopLaunchProjectID() (string, error) {
	id, err := session.LastProjectID()
	if err != nil || id == "" {
		return "", err
	}
	if _, err := project.ByID(id); err != nil {
		return "", nil
	}
	return id, nil
}

func openBoardDesktop() (*desktop.StoreSwitch, *syncboard.Dir, *project.Project, error) {
	id, err := DesktopLaunchProjectID()
	if err != nil {
		return nil, nil, nil, err
	}
	if id == "" {
		return desktop.NewStoreSwitch(emptyBoardStore()), nil, nil, nil
	}
	p, err := project.ByID(id)
	if err != nil {
		return desktop.NewStoreSwitch(emptyBoardStore()), nil, nil, nil
	}
	return openProjectBoard(p)
}

func openBoardCLI() (*desktop.StoreSwitch, *syncboard.Dir, *project.Project, error) {
	start, err := project.ResolveRoot("")
	if err != nil {
		return desktop.NewStoreSwitch(board.NewMemoryStore()), nil, nil, nil
	}
	p, err := project.Open(start)
	if err != nil {
		return desktop.NewStoreSwitch(board.NewMemoryStore()), nil, nil, err
	}
	return openProjectBoard(p)
}

func openProjectBoard(p *project.Project) (*desktop.StoreSwitch, *syncboard.Dir, *project.Project, error) {
	ws, err := project.OpenSyncWorkspace(p)
	if err != nil {
		return desktop.NewStoreSwitch(board.NewMemoryStore()), nil, p, err
	}
	inner, err := loadBoardStore(p, ws)
	if err != nil {
		return desktop.NewStoreSwitch(board.NewMemoryStore()), nil, p, err
	}
	return desktop.NewStoreSwitch(inner), ws, p, nil
}

func emptyBoardStore() board.Store {
	return &board.MemoryStore{}
}
