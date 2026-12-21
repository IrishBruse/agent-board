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
)

func Run() error {
	mygo.App.SetName("Localboard")
	if !mygo.App.RequestSingleInstanceLock() {
		return nil
	}

	store := board.NewMemoryStore()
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
			Content: ui.View(desktop.BoardView(store, func(refresh func()) { refreshBoard = refresh })),
		})
	})
	return mygo.App.Run()
}
