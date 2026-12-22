// Package command parses terminal commands that operate on the board.
package command

import (
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	"github.com/IrishBruse/agent-board/internal/board"
)

const cliName = "agent-board"

// Usage reports that no command was given.
func Usage() error {
	return fmt.Errorf("usage: %s list | move <key> <status> | sync …", cliName)
}

// Run executes one board command and writes its result to out.
func Run(args []string, store board.Store, out io.Writer) error {
	if len(args) == 0 {
		return Usage()
	}
	switch args[0] {
	case "sync":
		return runSync(args[1:], out)
	case "list":
		if len(args) != 1 {
			return errorsUsage("list")
		}
		items := store.List()
		writer := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
		if _, err := fmt.Fprintln(writer, "KEY\tSTATUS\tTITLE"); err != nil {
			return err
		}
		for _, item := range items {
			if item.Archived {
				continue
			}
			if _, err := fmt.Fprintf(writer, "%s\t%s\t%s\n", item.Key, item.Status, item.Title); err != nil {
				return err
			}
		}
		return writer.Flush()
	case "move":
		if len(args) != 3 {
			return errorsUsage("move <key> <status>")
		}
		status, ok := parseStatus(args[2])
		if !ok {
			return fmt.Errorf("unknown status %q (use To Do, In Progress, In Review, or Done)", args[2])
		}
		if err := store.Move(args[1], status); err != nil {
			return err
		}
		_, err := fmt.Fprintf(out, "Moved %s to %s\n", args[1], status)
		return err
	default:
		return fmt.Errorf("unknown command %q (use list, move, or sync)", args[0])
	}
}

func parseStatus(value string) (board.Status, bool) {
	for _, status := range []board.Status{board.ToDo, board.InProgress, board.InReview, board.Done} {
		if strings.EqualFold(value, string(status)) || strings.EqualFold(strings.ReplaceAll(value, "-", " "), string(status)) {
			return status, true
		}
	}
	return "", false
}

func errorsUsage(usage string) error { return fmt.Errorf("usage: %s %s", cliName, usage) }
