package desktop

import (
	"errors"
	"strings"

	"github.com/IrishBruse/agent-board/internal/board"
	"github.com/IrishBruse/agent-board/internal/syncboard"
)

// syncedStore is the working copy in .agent-board/working.json.
type syncedStore struct {
	ws    *syncboard.Dir
	items []board.Item
	local map[string]bool
}

// NewSyncedStore loads the working copy for a configured remote.
func NewSyncedStore(ws *syncboard.Dir) (*syncedStore, error) { return newSyncedStore(ws) }

func newSyncedStore(ws *syncboard.Dir) (*syncedStore, error) {
	s := &syncedStore{ws: ws, local: map[string]bool{}}
	if err := s.reload(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *syncedStore) List() []board.Item {
	out := make([]board.Item, len(s.items))
	for i, item := range s.items {
		out[i] = item
		out[i].Labels = append([]string(nil), item.Labels...)
	}
	return out
}

func (s *syncedStore) Get(key string) (board.Item, error) {
	for _, item := range s.items {
		if item.Key == key {
			item.Labels = append([]string(nil), item.Labels...)
			return item, nil
		}
	}
	return board.Item{}, errNotFound(key)
}

func (s *syncedStore) Create(title string, status board.Status) (board.Item, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return board.Item{}, errors.New("title is required")
	}
	card, err := s.ws.AddLocalCard(title, string(status))
	if err != nil {
		return board.Item{}, err
	}
	if err := s.reload(); err != nil {
		return board.Item{}, err
	}
	return board.Item{
		Key:    card.Key,
		Title:  card.Title,
		Status: board.Status(card.Status),
		Labels: append([]string(nil), card.Labels...),
	}, nil
}

func (s *syncedStore) Update(item board.Item) error {
	item.Title = strings.TrimSpace(item.Title)
	if item.Title == "" {
		return errors.New("title is required")
	}
	found := false
	for i := range s.items {
		if s.items[i].Key == item.Key {
			item.Labels = append([]string(nil), item.Labels...)
			s.items[i] = item
			found = true
			break
		}
	}
	if !found {
		return errNotFound(item.Key)
	}
	return s.save()
}

func (s *syncedStore) Move(key string, status board.Status) error {
	found := false
	for i := range s.items {
		if s.items[i].Key == key {
			s.items[i].Status = status
			found = true
			break
		}
	}
	if !found {
		return errNotFound(key)
	}
	return s.save()
}

func (s *syncedStore) SetArchived(key string, archived bool) error {
	found := false
	for i := range s.items {
		if s.items[i].Key == key {
			s.items[i].Archived = archived
			found = true
			break
		}
	}
	if !found {
		return errNotFound(key)
	}
	return s.save()
}

func (s *syncedStore) Delete(key string) error {
	if !s.local[key] && !strings.HasPrefix(key, "local/") {
		return errors.New("cannot delete a remote work item locally")
	}
	for i := range s.items {
		if s.items[i].Key == key {
			s.items = append(s.items[:i], s.items[i+1:]...)
			delete(s.local, key)
			return s.save()
		}
	}
	return errNotFound(key)
}

// Reload reads working.json again after a pull or a push.
func (s *syncedStore) Reload() error { return s.reload() }

func (s *syncedStore) reload() error {
	snap, err := s.ws.LoadWorking()
	if err != nil {
		return err
	}
	s.items = s.items[:0]
	s.local = map[string]bool{}
	for _, card := range snap.Cards {
		s.items = append(s.items, board.Item{
			Key:      card.Key,
			Title:    card.Title,
			Body:     card.Body,
			Labels:   append([]string(nil), card.Labels...),
			Status:   board.Status(card.Status),
			Archived: card.Archived,
		})
		if card.Local {
			s.local[card.Key] = true
		}
	}
	return nil
}

func (s *syncedStore) save() error {
	var snap syncboard.Snapshot
	for _, item := range s.items {
		snap.Cards = append(snap.Cards, syncboard.Card{
			Key:      item.Key,
			Title:    item.Title,
			Body:     item.Body,
			Status:   string(item.Status),
			Labels:   append([]string(nil), item.Labels...),
			Local:    s.local[item.Key],
			Archived: item.Archived,
		})
	}
	return s.ws.SaveWorking(snap)
}

type missingKey string

func errNotFound(key string) error { return missingKey(key) }

func (e missingKey) Error() string { return "work item not found: " + string(e) }
