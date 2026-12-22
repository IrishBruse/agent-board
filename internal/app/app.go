// Package app composes the board model and the native desktop interface.
package app

import (
	"fmt"
	"os"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"hello-native/internal/board"
	"hello-native/internal/command"
	"hello-native/internal/desktop"
	"hello-native/internal/syncboard"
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
			Title:   "Localboard",
			Width:   1440,
			Height:  920,
			Content: ui.View(desktop.BoardView(store, ws, func(refresh func()) { refreshBoard = refresh })),
		})
	})
	return mygo.App.Run()
}

func openBoard() (board.Store, *syncboard.Dir) {
	ws, err := syncboard.Open(".localboard")
	if err != nil || !ws.HasRemote() {
		return board.NewMemoryStore(), nil
	}
	store, err := desktop.NewSyncedStore(ws)
	if err != nil {
		return board.NewMemoryStore(), nil
	}
	return store, ws
}

func mygoSetAppName() { mygo.App.SetName("Localboard") }

func requestSingleInstanceLock() bool { return mygo.App.RequestSingleInstanceLock() }
