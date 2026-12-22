// Package session persists desktop session state under XDG state.
package session

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"github.com/IrishBruse/agent-board/internal/xdg"
)

const sessionFile = "session.json"

type file struct {
	LastProjectID string `json:"lastProjectID"`
}

// LastProjectID returns the last opened project id, or "" when unset.
func LastProjectID() (string, error) {
	dir, err := xdg.StateDir()
	if err != nil {
		return "", err
	}
	b, err := os.ReadFile(filepath.Join(dir, sessionFile))
	if err != nil {
		if os.IsNotExist(err) {
			return "", nil
		}
		return "", err
	}
	var f file
	if err := json.Unmarshal(b, &f); err != nil {
		return "", err
	}
	return f.LastProjectID, nil
}

// SetLastProjectID remembers which project was opened last.
func SetLastProjectID(id string) error {
	dir, err := xdg.StateDir()
	if err != nil {
		return err
	}
	if id == "" {
		return errors.New("session: empty project id")
	}
	b, err := json.Marshal(file{LastProjectID: id})
	if err != nil {
		return err
	}
	tmp := filepath.Join(dir, sessionFile+".tmp")
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(dir, sessionFile))
}
