package syncboard

import (
	"fmt"
	"sort"
)

// ConnectField is one value the user enters when linking a remote in the UI.
type ConnectField struct {
	Key         string
	Label       string
	Placeholder string
}

// Remote fetches and pushes board snapshots for one upstream type.
type Remote interface {
	Type() string
	DisplayName() string
	ConnectHint() string
	ConnectFields() []ConnectField
	BuildConfig(fields map[string]string) (RemoteConfig, error)
	Fetch(cfg RemoteConfig) (Snapshot, error)
	Push(cfg RemoteConfig, changes []Change, working Snapshot) (Snapshot, error)
	View(cfg RemoteConfig, key string) (Ticket, error)
	PushNote() string
}

var remotes = map[string]Remote{}

// Register adds a remote implementation. Packages call this from init.
func Register(r Remote) {
	if r == nil || r.Type() == "" {
		panic("syncboard: invalid remote")
	}
	if _, dup := remotes[r.Type()]; dup {
		panic("syncboard: duplicate remote " + r.Type())
	}
	remotes[r.Type()] = r
}

// RemoteByType returns a registered remote.
func RemoteByType(typ string) (Remote, bool) {
	r, ok := remotes[typ]
	return r, ok
}

// UIConnectors lists remotes the Push dialog can configure (excludes file).
func UIConnectors() []Remote {
	var list []Remote
	for _, r := range remotes {
		if len(r.ConnectFields()) == 0 {
			continue
		}
		list = append(list, r)
	}
	sort.Slice(list, func(i, j int) bool {
		return list[i].DisplayName() < list[j].DisplayName()
	})
	return list
}

func fetchRemote(cfg RemoteConfig) (Snapshot, error) {
	r, ok := remotes[cfg.Type]
	if !ok {
		return Snapshot{}, fmt.Errorf("unknown remote type %q", cfg.Type)
	}
	return r.Fetch(cfg)
}

func pushRemote(cfg RemoteConfig, changes []Change, working Snapshot) (Snapshot, error) {
	r, ok := remotes[cfg.Type]
	if !ok {
		return Snapshot{}, fmt.Errorf("unknown remote type %q", cfg.Type)
	}
	return r.Push(cfg, changes, working)
}