package project

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/IrishBruse/agent-board/internal/board"
)

type diskStore struct {
	boardPath   string
	projectPath string
}

// DiskStore reads and writes board.json at boardPath and assigns keys from projectPath.
func DiskStore(boardPath, projectPath string) board.Store {
	return &diskStore{boardPath: boardPath, projectPath: projectPath}
}

func (s *diskStore) List() []board.Item {
	b, err := os.ReadFile(s.boardPath)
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

func (s *diskStore) Create(title string, status board.Status) (board.Item, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return board.Item{}, errors.New("title is required")
	}
	meta, err := loadMeta(s.projectPath)
	if err != nil {
		return board.Item{}, err
	}
	if meta.NextKey < 1 {
		meta.NextKey = 1
	}
	key := fmt.Sprintf("%s-%d", meta.KeyPrefix, meta.NextKey)
	meta.NextKey++
	if err := writeJSON(s.projectPath, meta); err != nil {
		return board.Item{}, err
	}
	items := s.List()
	item := board.Item{Key: key, Title: title, Status: status}
	items = append(items, item)
	if err := s.saveItems(items); err != nil {
		return board.Item{}, err
	}
	return item, nil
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
	return s.saveItems(items)
}

func (s *diskStore) SetArchived(key string, archived bool) error {
	items := s.List()
	found := false
	for i := range items {
		if items[i].Key == key {
			items[i].Archived = archived
			found = true
			break
		}
	}
	if !found {
		return errors.New("work item not found: " + key)
	}
	return s.saveItems(items)
}

func (s *diskStore) saveItems(items []board.Item) error {
	b, err := json.MarshalIndent(struct {
		Items []board.Item `json:"items"`
	}{Items: items}, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	tmp := s.boardPath + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, s.boardPath)
}