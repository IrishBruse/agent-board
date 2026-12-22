package file

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/IrishBruse/agent-board/internal/syncboard"
)

func init() { syncboard.Register(remote{}) }

type remote struct{}

func (remote) Type() string        { return "file" }
func (remote) DisplayName() string { return "File" }
func (remote) ConnectHint() string {
	return "Pull from a JSON snapshot on disk. No gh or acli required."
}
func (remote) ConnectFields() []syncboard.ConnectField {
	return []syncboard.ConnectField{{
		Key: "path", Label: "Snapshot file", Placeholder: "/path/to/board-snapshot.json",
	}}
}
func (remote) PushNote() string {
	return "Writes the working copy back to the snapshot file. Rows marked IRREVERSIBLE are new cards that upstream did not have yet."
}

func (remote) BuildConfig(fields map[string]string) (syncboard.RemoteConfig, error) {
	path := strings.TrimSpace(fields["path"])
	if path == "" {
		return syncboard.RemoteConfig{}, fmt.Errorf("file remote needs a snapshot path")
	}
	return syncboard.RemoteConfig{Type: "file", Path: path}, nil
}

func (remote) Fetch(cfg syncboard.RemoteConfig) (syncboard.Snapshot, error) {
	if cfg.Path == "" {
		return syncboard.Snapshot{}, fmt.Errorf("file remote needs path")
	}
	b, err := os.ReadFile(cfg.Path)
	if err != nil {
		if os.IsNotExist(err) {
			return syncboard.Snapshot{}, nil
		}
		return syncboard.Snapshot{}, err
	}
	var s syncboard.Snapshot
	if err := json.Unmarshal(b, &s); err != nil {
		return syncboard.Snapshot{}, err
	}
	return s, nil
}

func (remote) Push(cfg syncboard.RemoteConfig, _ []syncboard.Change, working syncboard.Snapshot) (syncboard.Snapshot, error) {
	if cfg.Path == "" {
		return syncboard.Snapshot{}, fmt.Errorf("file remote needs path")
	}
	published := working
	for i := range published.Cards {
		published.Cards[i].Local = false
	}
	return published, writeSnapshot(cfg.Path, published)
}

func writeSnapshot(path string, s syncboard.Snapshot) error {
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func (remote) View(cfg syncboard.RemoteConfig, key string) (syncboard.Ticket, error) {
	snap, err := (remote{}).Fetch(cfg)
	if err != nil {
		return syncboard.Ticket{}, err
	}
	for _, card := range snap.Cards {
		if card.Key != key {
			continue
		}
		body := strings.TrimSpace(card.Body)
		if body == "" {
			body = "(No description in snapshot)"
		}
		return syncboard.Ticket{
			Key:    card.Key,
			Title:  card.Title,
			Body:   body,
			Status: card.Status,
			Labels: append([]string(nil), card.Labels...),
		}, nil
	}
	return syncboard.Ticket{}, fmt.Errorf("work item not found: %s", key)
}