package app

import (
	"os"
	"path/filepath"

	"github.com/IrishBruse/agent-board/internal/board"
	"github.com/IrishBruse/agent-board/internal/desktop"
	"github.com/IrishBruse/agent-board/internal/project"
	"github.com/IrishBruse/agent-board/internal/syncboard"
)

func loadBoardStore(p *project.Project, ws *syncboard.Dir) (board.Store, error) {
	if ws != nil && ws.HasRemote() {
		return desktop.NewSyncedStore(ws)
	}
	if p.HasTicketFiles() {
		return board.NewMarkdownStore(p.TicketsDir(), p.KeyPrefix), nil
	}
	path := p.BoardPath()
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return project.DiskStore(path, filepath.Join(p.Dir(), "project.json")), nil
	}
	return project.DiskStore(path, filepath.Join(p.Dir(), "project.json")), nil
}
