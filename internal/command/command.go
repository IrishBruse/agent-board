// Package command parses terminal commands that operate on the board.
package command

import (
	"fmt"
	"io"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/IrishBruse/agent-board/internal/board"
)

const cliName = "agent-board"

// Usage reports that no command was given.
func Usage() error {
	return fmt.Errorf("usage: %s list | show <key> | create <title> | edit <key> | delete <key> | archive <key> | unarchive <key> | move <key> <status> | tickets init | sync …", cliName)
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
	case "show":
		if len(args) != 2 {
			return errorsUsage("show <key>")
		}
		item, err := store.Get(args[1])
		if err != nil {
			return err
		}
		return writeItem(out, item)
	case "create":
		return runCreate(args[1:], store, out)
	case "edit":
		return runEdit(args[1:], store, out)
	case "delete":
		if len(args) != 2 {
			return errorsUsage("delete <key>")
		}
		if err := store.Delete(args[1]); err != nil {
			return err
		}
		_, err := fmt.Fprintf(out, "Deleted %s\n", args[1])
		return err
	case "archive":
		return runSetArchived(args[1:], store, out, true)
	case "unarchive":
		return runSetArchived(args[1:], store, out, false)
	case "move":
		if len(args) != 3 {
			return errorsUsage("move <key> <status>")
		}
		status, ok := board.ParseStatus(args[2])
		if !ok {
			return fmt.Errorf("unknown status %q (use To Do, In Progress, In Review, or Done)", args[2])
		}
		if err := store.Move(args[1], status); err != nil {
			return err
		}
		_, err := fmt.Fprintf(out, "Moved %s to %s\n", args[1], status)
		return err
	default:
		return fmt.Errorf("unknown command %q (use list, show, create, edit, delete, archive, unarchive, move, tickets, or sync)", args[0])
	}
}

func runSetArchived(args []string, store board.Store, out io.Writer, archived bool) error {
	name := "archive"
	if !archived {
		name = "unarchive"
	}
	if len(args) != 1 {
		return errorsUsage(name + " <key>")
	}
	if err := store.SetArchived(args[0], archived); err != nil {
		return err
	}
	verb := "Archived"
	if !archived {
		verb = "Unarchived"
	}
	_, err := fmt.Fprintf(out, "%s %s\n", verb, args[0])
	return err
}

func runCreate(args []string, store board.Store, out io.Writer) error {
	flags, title, err := parseItemFlags(args, true)
	if err != nil {
		return err
	}
	if title == "" {
		return errorsUsage("create [--status <status>] [--body <text>] [--label <name>] <title>")
	}
	status := board.ToDo
	if flags.status != "" {
		parsed, ok := board.ParseStatus(flags.status)
		if !ok {
			return fmt.Errorf("unknown status %q (use To Do, In Progress, In Review, or Done)", flags.status)
		}
		status = parsed
	}
	item, err := store.Create(title, status)
	if err != nil {
		return err
	}
	if flags.bodySet || len(flags.labels) > 0 {
		item.Body = flags.body
		item.Labels = flags.labels
		if err := store.Update(item); err != nil {
			return err
		}
	}
	_, err = fmt.Fprintf(out, "Created %s\n", item.Key)
	return err
}

func runEdit(args []string, store board.Store, out io.Writer) error {
	if len(args) == 0 {
		return errorsUsage("edit <key> [--title <text>] [--status <status>] [--body <text>] [--label <name>]")
	}
	key := args[0]
	flags, extra, err := parseItemFlags(args[1:], false)
	if err != nil {
		return err
	}
	if extra != "" {
		return errorsUsage("edit <key> [--title <text>] [--status <status>] [--body <text>] [--label <name>]")
	}
	item, err := store.Get(key)
	if err != nil {
		return err
	}
	if flags.title != "" {
		item.Title = flags.title
	}
	if flags.status != "" {
		status, ok := board.ParseStatus(flags.status)
		if !ok {
			return fmt.Errorf("unknown status %q (use To Do, In Progress, In Review, or Done)", flags.status)
		}
		item.Status = status
	}
	if flags.bodySet {
		item.Body = flags.body
	}
	if flags.labelsSet {
		item.Labels = flags.labels
	}
	if err := store.Update(item); err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "Updated %s\n", item.Key)
	return err
}

type itemFlags struct {
	title     string
	status    string
	body      string
	bodySet   bool
	labels    []string
	labelsSet bool
}

func parseItemFlags(args []string, titleFromRest bool) (itemFlags, string, error) {
	var flags itemFlags
	var rest []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch arg {
		case "--title":
			if i+1 >= len(args) {
				return flags, "", fmt.Errorf("missing value for --title")
			}
			i++
			flags.title = args[i]
		case "--status":
			if i+1 >= len(args) {
				return flags, "", fmt.Errorf("missing value for --status")
			}
			i++
			flags.status = args[i]
		case "--body":
			if i+1 >= len(args) {
				return flags, "", fmt.Errorf("missing value for --body")
			}
			i++
			body, err := readBodyFlag(args[i])
			if err != nil {
				return flags, "", err
			}
			flags.body = body
			flags.bodySet = true
		case "--label":
			if i+1 >= len(args) {
				return flags, "", fmt.Errorf("missing value for --label")
			}
			i++
			flags.labels = append(flags.labels, args[i])
			flags.labelsSet = true
		default:
			if strings.HasPrefix(arg, "-") {
				return flags, "", fmt.Errorf("unknown flag %q", arg)
			}
			rest = append(rest, arg)
		}
	}
	title := flags.title
	if titleFromRest {
		title = strings.TrimSpace(strings.Join(rest, " "))
		if flags.title != "" {
			title = flags.title
		}
	} else if len(rest) > 0 {
		return flags, strings.Join(rest, " "), nil
	}
	return flags, title, nil
}

func readBodyFlag(value string) (string, error) {
	if value != "-" {
		return value, nil
	}
	b, err := io.ReadAll(os.Stdin)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func writeItem(out io.Writer, item board.Item) error {
	if _, err := fmt.Fprintf(out, "KEY\t%s\nSTATUS\t%s\nTITLE\t%s\n", item.Key, item.Status, item.Title); err != nil {
		return err
	}
	if len(item.Labels) > 0 {
		if _, err := fmt.Fprintf(out, "LABELS\t%s\n", strings.Join(item.Labels, ", ")); err != nil {
			return err
		}
	}
	if item.Archived {
		if _, err := fmt.Fprintln(out, "ARCHIVED\ttrue"); err != nil {
			return err
		}
	}
	if body := strings.TrimSpace(item.Body); body != "" {
		if _, err := fmt.Fprintf(out, "\n%s\n", body); err != nil {
			return err
		}
	}
	return nil
}

func errorsUsage(usage string) error { return fmt.Errorf("usage: %s %s", cliName, usage) }
