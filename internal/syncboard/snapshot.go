// Package syncboard keeps a local board copy and a fetched upstream snapshot,
// then plans pushes so irreversible remote actions stay visible before they run.
package syncboard

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// Card is one work item in a snapshot.
type Card struct {
	Key    string   `json:"key"`
	Title  string   `json:"title"`
	Body   string   `json:"body,omitempty"`
	Status string   `json:"status"`
	Labels []string `json:"labels,omitempty"`
	// Local is true when the card exists only in the working copy.
	// Pushing it creates a remote issue. Jira cannot undo that create.
	Local bool `json:"local,omitempty"`
	// Archived hides the card on the board locally; it is not sent to the remote.
	Archived bool `json:"archived,omitempty"`
}

// Snapshot is a full board at one moment.
type Snapshot struct {
	Cards []Card `json:"cards"`
}

func (s Snapshot) byKey() map[string]Card {
	m := make(map[string]Card, len(s.Cards))
	for _, c := range s.Cards {
		m[c.Key] = c
	}
	return m
}

// Change is one outbound step from upstream to the working copy.
type Change struct {
	Action       string `json:"action"`
	Key          string `json:"key"`
	Summary      string `json:"summary"`
	Irreversible bool   `json:"irreversible"`
}

// Diff lists what push would send. Create is irreversible.
func Diff(upstream, working Snapshot) []Change {
	up := upstream.byKey()
	var out []Change
	for _, card := range working.Cards {
		prev, ok := up[card.Key]
		if !ok || card.Local {
			out = append(out, Change{
				Action:       "create",
				Key:          card.Key,
				Summary:      fmt.Sprintf("create %q in %s", card.Title, card.Status),
				Irreversible: true,
			})
			continue
		}
		if prev.Status != card.Status {
			out = append(out, Change{
				Action:  "transition",
				Key:     card.Key,
				Summary: fmt.Sprintf("%s: %s -> %s", card.Key, prev.Status, card.Status),
			})
		}
		if prev.Title != card.Title {
			out = append(out, Change{
				Action:  "retitle",
				Key:     card.Key,
				Summary: fmt.Sprintf("%s title: %q -> %q", card.Key, prev.Title, card.Title),
			})
		}
	}
	return out
}

// HasIrreversible reports whether any change creates a remote issue.
func HasIrreversible(changes []Change) bool {
	for _, c := range changes {
		if c.Irreversible {
			return true
		}
	}
	return false
}

// RemoteConfig selects the upstream connection.
type RemoteConfig struct {
	Type    string `json:"type"` // file, jira, or github
	Path    string `json:"path,omitempty"`
	Project string `json:"project,omitempty"`
	Repo    string `json:"repo,omitempty"`
}

// Dir is the sync workspace on disk.
type Dir struct {
	Root string
}

// Open returns the workspace at root, creating it when missing.
func Open(root string) (*Dir, error) {
	if root == "" {
		root = WorkspaceDir
	}
	if err := os.MkdirAll(root, 0o755); err != nil {
		return nil, err
	}
	return &Dir{Root: root}, nil
}

func (d *Dir) path(name string) string { return filepath.Join(d.Root, name) }

// HasRemote reports whether remote.json exists.
func (d *Dir) HasRemote() bool {
	_, err := os.Stat(d.path("remote.json"))
	return err == nil
}

func (d *Dir) LoadRemote() (RemoteConfig, error) {
	var cfg RemoteConfig
	err := readJSON(d.path("remote.json"), &cfg)
	return cfg, err
}

func (d *Dir) SaveRemote(cfg RemoteConfig) error {
	return writeJSON(d.path("remote.json"), cfg)
}

// ClearRemote removes remote.json so the board uses local storage only.
func (d *Dir) ClearRemote() error {
	err := os.Remove(d.path("remote.json"))
	if os.IsNotExist(err) {
		return nil
	}
	return err
}

func (d *Dir) LoadUpstream() (Snapshot, error) {
	var s Snapshot
	err := readJSON(d.path("upstream.json"), &s)
	if os.IsNotExist(err) {
		return Snapshot{}, nil
	}
	return s, err
}

func (d *Dir) SaveUpstream(s Snapshot) error { return writeJSON(d.path("upstream.json"), s) }

func (d *Dir) LoadWorking() (Snapshot, error) {
	var s Snapshot
	err := readJSON(d.path("working.json"), &s)
	if os.IsNotExist(err) {
		return Snapshot{}, nil
	}
	return s, err
}

func (d *Dir) SaveWorking(s Snapshot) error { return writeJSON(d.path("working.json"), s) }

// Fetch replaces upstream.json from the configured remote. It does not change working.json.
func (d *Dir) Fetch() (Snapshot, error) {
	cfg, err := d.LoadRemote()
	if err != nil {
		return Snapshot{}, err
	}
	snap, err := fetchRemote(cfg)
	if err != nil {
		return Snapshot{}, err
	}
	if err := d.SaveUpstream(snap); err != nil {
		return Snapshot{}, err
	}
	return snap, nil
}

// FetchAndPull fetches upstream from the remote, then copies it into the
// working copy when there are no unpushed local edits.
func (d *Dir) FetchAndPull() error {
	if _, err := d.Fetch(); err != nil {
		return err
	}
	return d.Pull()
}

// Pull copies upstream into working when the working copy matches upstream
// or is empty. It refuses when Diff is non-empty so local edits are not dropped.
func (d *Dir) Pull() error {
	up, err := d.LoadUpstream()
	if err != nil {
		return err
	}
	work, err := d.LoadWorking()
	if err != nil {
		return err
	}
	if len(work.Cards) > 0 && len(Diff(up, work)) > 0 {
		return fmt.Errorf("working copy has unpushed changes; run agent-board sync status, or agent-board sync pull --force to drop them")
	}
	return d.SaveWorking(cloneSnapshot(up))
}

// PullForce replaces the working copy with upstream.
func (d *Dir) PullForce() error {
	up, err := d.LoadUpstream()
	if err != nil {
		return err
	}
	return d.SaveWorking(cloneSnapshot(up))
}

// Status returns the push plan against the last fetch.
func (d *Dir) Status() ([]Change, error) {
	up, err := d.LoadUpstream()
	if err != nil {
		return nil, err
	}
	work, err := d.LoadWorking()
	if err != nil {
		return nil, err
	}
	return Diff(up, work), nil
}

// Push sends the plan to the remote. Irreversible creates run only when confirmIrreversible is true.
// After a successful push, upstream is set to the working copy with Local cleared.
func (d *Dir) Push(confirmIrreversible bool) ([]Change, error) {
	changes, err := d.Status()
	if err != nil {
		return nil, err
	}
	if len(changes) == 0 {
		return nil, nil
	}
	if HasIrreversible(changes) && !confirmIrreversible {
		return changes, fmt.Errorf("push blocked: %d irreversible change(s); review them in the Agent Board window", countIrreversible(changes))
	}
	cfg, err := d.LoadRemote()
	if err != nil {
		return nil, err
	}
	work, err := d.LoadWorking()
	if err != nil {
		return nil, err
	}
	published, err := pushRemote(cfg, changes, work)
	if err != nil {
		return changes, err
	}
	for i := range published.Cards {
		published.Cards[i].Local = false
	}
	if err := d.SaveWorking(published); err != nil {
		return changes, err
	}
	if err := d.SaveUpstream(published); err != nil {
		return changes, err
	}
	return changes, nil
}

// AddLocalCard appends a card that exists only locally. Its key is local/<id> until a remote assigns one.
func (d *Dir) AddLocalCard(title, status string) (Card, error) {
	work, err := d.LoadWorking()
	if err != nil {
		return Card{}, err
	}
	id := make([]byte, 4)
	if _, err := rand.Read(id); err != nil {
		return Card{}, err
	}
	card := Card{
		Key:    "local/" + hex.EncodeToString(id),
		Title:  title,
		Status: status,
		Local:  true,
	}
	work.Cards = append(work.Cards, card)
	return card, d.SaveWorking(work)
}

// Move changes status in the working copy only.
func (d *Dir) Move(key, status string) error {
	work, err := d.LoadWorking()
	if err != nil {
		return err
	}
	for i := range work.Cards {
		if work.Cards[i].Key == key {
			work.Cards[i].Status = status
			return d.SaveWorking(work)
		}
	}
	return fmt.Errorf("work item not found: %s", key)
}

func countIrreversible(changes []Change) int {
	n := 0
	for _, c := range changes {
		if c.Irreversible {
			n++
		}
	}
	return n
}

func cloneSnapshot(s Snapshot) Snapshot {
	b, _ := json.Marshal(s)
	var out Snapshot
	_ = json.Unmarshal(b, &out)
	return out
}

func readJSON(path string, dest any) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, dest)
}

func writeJSON(path string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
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
