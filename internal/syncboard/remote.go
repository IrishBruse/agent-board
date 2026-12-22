package syncboard

import (
	"encoding/json"
	"fmt"
	"os"
)

func fetchRemote(cfg RemoteConfig) (Snapshot, error) {
	switch cfg.Type {
	case "file":
		return fetchFile(cfg.Path)
	case "jira":
		return fetchJira(cfg)
	default:
		return Snapshot{}, fmt.Errorf("unknown remote type %q (use file or jira)", cfg.Type)
	}
}

func pushRemote(cfg RemoteConfig, changes []Change, working Snapshot) (Snapshot, error) {
	switch cfg.Type {
	case "file":
		return pushFile(cfg.Path, working)
	case "jira":
		return pushJira(cfg, changes, working)
	default:
		return Snapshot{}, fmt.Errorf("unknown remote type %q", cfg.Type)
	}
}

func fetchFile(path string) (Snapshot, error) {
	if path == "" {
		return Snapshot{}, fmt.Errorf("file remote needs path")
	}
	var s Snapshot
	b, err := os.ReadFile(path)
	if err != nil {
		return Snapshot{}, err
	}
	if err := json.Unmarshal(b, &s); err != nil {
		return Snapshot{}, err
	}
	return s, nil
}

func pushFile(path string, working Snapshot) (Snapshot, error) {
	published := working
	for i := range published.Cards {
		published.Cards[i].Local = false
	}
	b, err := json.MarshalIndent(published, "", "  ")
	if err != nil {
		return Snapshot{}, err
	}
	return published, os.WriteFile(path, append(b, '\n'), 0o644)
}
