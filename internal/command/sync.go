package command

import (
	"fmt"
	"io"
	"path/filepath"
	"text/tabwriter"

	"github.com/IrishBruse/agent-board/internal/project"
	"github.com/IrishBruse/agent-board/internal/syncboard"
)

func runSync(args []string, out io.Writer) error {
	if len(args) == 0 {
		return errorsUsage("sync <init file|status>")
	}
	switch args[0] {
	case "init":
		return syncInitFile(args[1:], out)
	case "fetch", "pull", "push", "add", "move":
		return fmt.Errorf("%s runs only in the Agent Board window (Push…)", args[0])
	case "status":
		ws, err := openSyncDir()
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

func openSyncDir() (*syncboard.Dir, error) {
	root, err := project.ResolveRoot("")
	if err != nil {
		return nil, err
	}
	p, err := project.Open(root)
	if err != nil {
		return nil, err
	}
	return project.OpenSyncWorkspace(p)
}

func syncInitFile(args []string, out io.Writer) error {
	if len(args) != 2 || args[0] != "file" {
		return errorsUsage("sync init file <path> (Jira/GitHub: use Push… in Agent Board)")
	}
	ws, err := openSyncDir()
	if err != nil {
		return err
	}
	cfg := syncboard.RemoteConfig{Type: "file", Path: args[1]}
	if err := ws.SaveRemote(cfg); err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "Wrote %s (%s)\n", filepath.Join(ws.Root, "remote.json"), cfg.Type)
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
