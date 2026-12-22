// Package app composes the board model and the native desktop interface.
package app

import (
	"fmt"
	"os"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/IrishBruse/agent-board/internal/board"
	"github.com/IrishBruse/agent-board/internal/command"
	"github.com/IrishBruse/agent-board/internal/desktop"
	"github.com/IrishBruse/agent-board/internal/syncboard"
)

func Run() error {
	mygoSetAppName()
	if !requestSingleInstanceLock() {
		return nil
	}

	store, ws := openBoard()
	if len(os.Args) > 1 {
		return command.Run(os.Args[1:], store, os.Stdout)
	}

	var refreshBoard func()
	connectRemote := func() error {
		if ws == nil {
			return fmt.Errorf("sync workspace is not available")
		}
		synced, err := desktop.NewSyncedStore(ws)
		if err != nil {
			return err
		}
		store.Set(synced)
		if refreshBoard != nil {
			refreshBoard()
		}
		return nil
	}
	runCommand := func(args []string) {
		if err := command.Run(args, store, os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
		if refreshBoard != nil {
			refreshBoard()
		}
	}
	mygo.App.OnSecondInstance(func(args []string, _ string) {
		runCommand(args)
		mygo.App.Show()
		mygo.App.Focus()
	})
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "Agent Board",
			Width:   1440,
			Height:  920,
			Content: ui.View(desktop.BoardView(store, ws, connectRemote, func(refresh func()) { refreshBoard = refresh })),
		})
	})
	return mygo.App.Run()
}

func openBoard() (*desktop.StoreSwitch, *syncboard.Dir) {
	ws, err := syncboard.Open(syncboard.WorkspaceDir)
	if err != nil {
		return desktop.NewStoreSwitch(board.NewMemoryStore()), nil
	}
	store := desktop.NewStoreSwitch(board.NewMemoryStore())
	if ws.HasRemote() {
		if synced, err := desktop.NewSyncedStore(ws); err == nil {
			store.Set(synced)
		}
	}
	return store, ws
}

func mygoSetAppName() { mygo.App.SetName("AgentBoard") }

func requestSingleInstanceLock() bool { return mygo.App.RequestSingleInstanceLock() }
