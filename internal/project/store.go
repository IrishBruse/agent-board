package project

import (
	"encoding/json"
	"errors"
	"os"

	"github.com/IrishBruse/agent-board/internal/board"
)

type diskStore struct {
	path string
}

// DiskStore reads and writes board.json at path.
func DiskStore(path string) board.Store {
	return &diskStore{path: path}
}

func (s *diskStore) List() []board.Item {
	b, err := os.ReadFile(s.path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return nil
	}
	var snap struct {
		Items []board.Item `json:"items"`
	}
	if err := json.Unmarshal(b, &snap); err != nil {
		return nil
	}
	out := make([]board.Item, len(snap.Items))
	for i, item := range snap.Items {
		out[i] = item
		out[i].Labels = append([]string(nil), item.Labels...)
	}
	return out
}

func (s *diskStore) Move(key string, status board.Status) error {
	items := s.List()
	found := false
	for i := range items {
		if items[i].Key == key {
			items[i].Status = status
			found = true
			break
		}
	}
	if !found {
		return errors.New("work item not found: " + key)
	}
	b, err := json.MarshalIndent(struct {
		Items []board.Item `json:"items"`
	}{Items: items}, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}