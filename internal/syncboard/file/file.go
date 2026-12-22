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
func (remote) ConnectHint() string { return "" }
func (remote) ConnectFields() []syncboard.ConnectField {
	return nil
}
func (remote) PushNote() string { return "" }

func (remote) BuildConfig(fields map[string]string) (syncboard.RemoteConfig, error) {
	path := strings.TrimSpace(fields["path"])
	if path == "" {
		return syncboard.RemoteConfig{}, fmt.Errorf("file remote needs path")
	}
	return syncboard.RemoteConfig{Type: "file", Path: path}, nil
}

func (remote) Fetch(cfg syncboard.RemoteConfig) (syncboard.Snapshot, error) {
	if cfg.Path == "" {
		return syncboard.Snapshot{}, fmt.Errorf("file remote needs path")
	}
	var s syncboard.Snapshot
	b, err := os.ReadFile(cfg.Path)
	if err != nil {
		return syncboard.Snapshot{}, err
	}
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
	b, err := json.MarshalIndent(published, "", "  ")
	if err != nil {
		return syncboard.Snapshot{}, err
	}
	return published, os.WriteFile(cfg.Path, append(b, '\n'), 0o644)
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