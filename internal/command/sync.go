package command

import (
	"fmt"
	"io"
	"text/tabwriter"

	"hello-native/internal/syncboard"
)

func runSync(args []string, out io.Writer) error {
	if len(args) == 0 {
		return errorsUsage("sync <init|status>")
	}
	root := ".localboard"
	switch args[0] {
	case "init":
		return syncInit(args[1:], root, out)
	case "fetch", "pull", "push", "add", "move":
		return fmt.Errorf("%s runs only in the Localboard window (Push…)", args[0])
	case "status":
		ws, err := syncboard.Open(root)
		if err != nil {
			return err
		}
		changes, err := ws.Status()
		if err != nil {
			return err
		}
		return writePlan(out, changes)
	default:
		return fmt.Errorf("unknown sync command %q", args[0])
	}
}

func syncInit(args []string, root string, out io.Writer) error {
	if len(args) < 1 {
		return errorsUsage("sync init file <path> | sync init jira <project>")
	}
	ws, err := syncboard.Open(root)
	if err != nil {
		return err
	}
	var cfg syncboard.RemoteConfig
	switch args[0] {
	case "file":
		if len(args) != 2 {
			return errorsUsage("sync init file <path>")
		}
		cfg = syncboard.RemoteConfig{Type: "file", Path: args[1]}
	case "jira":
		if len(args) != 2 {
			return errorsUsage("sync init jira <project>")
		}
		cfg = syncboard.RemoteConfig{Type: "jira", Project: args[1]}
	default:
		return fmt.Errorf("unknown remote %q (use file or jira)", args[0])
	}
	if err := ws.SaveRemote(cfg); err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "Wrote %s/remote.json (%s)\n", root, cfg.Type)
	return err
}

func writePlan(out io.Writer, changes []syncboard.Change) error {
	if len(changes) == 0 {
		_, err := fmt.Fprintln(out, "Working copy matches upstream")
		return err
	}
	w := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "ACTION\tKEY\tNOTE\tSUMMARY")
	for _, c := range changes {
		note := ""
		if c.Irreversible {
			note = "IRREVERSIBLE"
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", c.Action, c.Key, note, c.Summary)
	}
	return w.Flush()
}
