package desktop

import "github.com/IrishBruse/agent-board/internal/board"

// StoreSwitch holds the active board store so the UI can switch to a synced
// copy after Jira is connected without restarting the app.
type StoreSwitch struct {
	inner board.Store
}

// NewStoreSwitch returns a switch backed by store.
func NewStoreSwitch(store board.Store) *StoreSwitch {
	return &StoreSwitch{inner: store}
}

func (s *StoreSwitch) List() []board.Item { return s.inner.List() }

func (s *StoreSwitch) Get(key string) (board.Item, error) { return s.inner.Get(key) }

func (s *StoreSwitch) Create(title string, status board.Status) (board.Item, error) {
	return s.inner.Create(title, status)
}

func (s *StoreSwitch) Update(item board.Item) error { return s.inner.Update(item) }

func (s *StoreSwitch) Move(key string, status board.Status) error {
	return s.inner.Move(key, status)
}

func (s *StoreSwitch) SetArchived(key string, archived bool) error {
	return s.inner.SetArchived(key, archived)
}

func (s *StoreSwitch) Delete(key string) error { return s.inner.Delete(key) }

// Set replaces the active store.
func (s *StoreSwitch) Set(store board.Store) { s.inner = store }

// ReloadSynced refreshes the working copy when the active store is synced.
func (s *StoreSwitch) ReloadSynced() {
	if synced, ok := s.inner.(*syncedStore); ok {
		_ = synced.Reload()
	}
}
