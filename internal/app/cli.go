package app

import (
	"io"
	"os"

	"github.com/IrishBruse/agent-board/internal/board"
	"github.com/IrishBruse/agent-board/internal/command"
)

// RunCLI runs board subcommands without starting the desktop window.
// If Agent Board is already running, MyGo forwards the args to that process
// and RunCLI returns nil.
func RunCLI(args []string) error {
	return runCLI(args, os.Stdout)
}

func runCLI(args []string, out io.Writer) error {
	mygoSetAppName()
	if !requestSingleInstanceLock() {
		return nil
	}
	if len(args) == 0 {
		return command.Usage()
	}
	store := board.NewMemoryStore()
	if err := command.Run(args, store, out); err != nil {
		return err
	}
	return nil
}