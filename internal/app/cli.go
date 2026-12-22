package app

import (
	"fmt"
	"io"
	"os"

	"github.com/IrishBruse/agent-board/internal/command"
	"github.com/IrishBruse/agent-board/internal/project"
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
	store, _, _, err := openBoardCLI()
	if err != nil {
		return err
	}
	return command.Run(args, store, out)
}

// RunTickets handles repo ticket-directory commands without the desktop lock.
func RunTickets(args []string) error {
	return runTickets(args, os.Stdout)
}

func runTickets(args []string, out io.Writer) error {
	if len(args) != 1 || args[0] != "init" {
		return fmt.Errorf("usage: agent-board tickets init")
	}
	root, err := project.ResolveRoot("")
	if err != nil {
		return err
	}
	p, err := project.Open(root)
	if err != nil {
		return err
	}
	if err := p.InitTickets(); err != nil {
		return err
	}
	if err := p.EnsureRepoConfig(); err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "Tickets directory %s\n", p.TicketsDir())
	return err
}
