package project

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/IrishBruse/agent-board/internal/syncboard"
	"github.com/IrishBruse/agent-board/internal/xdg"
)

// Meta is one row in projects.json and project.json.
type Meta struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Root      string `json:"root"`
	KeyPrefix string `json:"keyPrefix"`
	NextKey   int    `json:"nextKey,omitempty"`
}

type indexFile struct {
	Projects []Meta `json:"projects"`
}

// Project is a board bound to one repo root.
type Project struct {
	Meta
	dir string
}

// Dir is the per-project data directory under XDG data.
func (p *Project) Dir() string { return p.dir }

// BoardPath is the local board file when no remote is linked.
func (p *Project) BoardPath() string { return filepath.Join(p.dir, "board.json") }

// TicketsDir is the markdown ticket directory in the repo (.agent-board/tickets/).
func (p *Project) TicketsDir() string {
	return filepath.Join(repoWorkspace(p.Root), "tickets")
}

// HasTicketFiles reports whether the repo ticket directory exists.
func (p *Project) HasTicketFiles() bool {
	st, err := os.Stat(p.TicketsDir())
	return err == nil && st.IsDir()
}

// InitTickets creates .agent-board/tickets/ and project.json in the repo.
func (p *Project) InitTickets() error {
	if err := os.MkdirAll(p.TicketsDir(), 0o755); err != nil {
		return err
	}
	return p.EnsureRepoConfig()
}

// Open finds or creates the project for root.
func Open(root string) (*Project, error) {
	canon, err := ResolveRoot(root)
	if err != nil {
		return nil, err
	}
	id := makeID(canon)
	data, err := xdg.DataDir()
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(data, "projects", id)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	projPath := filepath.Join(dir, "project.json")
	meta, err := loadMeta(projPath)
	if err != nil {
		if !os.IsNotExist(err) {
			return nil, err
		}
		meta = Meta{
			ID:        id,
			Name:      filepath.Base(canon),
			Root:      canon,
			KeyPrefix: defaultKeyPrefix(filepath.Base(canon)),
			NextKey:   1,
		}
		if err := writeJSON(projPath, meta); err != nil {
			return nil, err
		}
	} else {
		if meta.Root != canon {
			meta.Root = canon
			if err := writeJSON(projPath, meta); err != nil {
				return nil, err
			}
		}
	}
	if err := migrateRepoLayout(canon); err != nil {
		return nil, err
	}
	if rf, err := LoadRepoConfig(canon); err != nil {
		return nil, err
	} else if rf.Name != "" || rf.KeyPrefix != "" {
		meta = mergeRepoIntoMeta(meta, rf)
		if err := writeJSON(projPath, meta); err != nil {
			return nil, err
		}
	}
	p := &Project{Meta: meta, dir: dir}
	if err := p.EnsureRepoConfig(); err != nil {
		return nil, err
	}
	if err := upsertIndex(meta); err != nil {
		return nil, err
	}
	return p, nil
}

// ByID returns a known project.
func ByID(id string) (*Project, error) {
	list, err := List()
	if err != nil {
		return nil, err
	}
	for _, m := range list {
		if m.ID == id {
			return openMeta(m)
		}
	}
	return nil, fmt.Errorf("unknown project %q", id)
}

// List returns every project in projects.json.
func List() ([]Meta, error) {
	data, err := xdg.DataDir()
	if err != nil {
		return nil, err
	}
	path := filepath.Join(data, "projects.json")
	var idx indexFile
	if err := readJSON(path, &idx); os.IsNotExist(err) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	out := make([]Meta, len(idx.Projects))
	copy(out, idx.Projects)
	return out, nil
}

func openMeta(m Meta) (*Project, error) {
	data, err := xdg.DataDir()
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(data, "projects", m.ID)
	return &Project{Meta: m, dir: dir}, nil
}

func loadMeta(path string) (Meta, error) {
	var m Meta
	err := readJSON(path, &m)
	return m, err
}

func upsertIndex(m Meta) error {
	data, err := xdg.DataDir()
	if err != nil {
		return err
	}
	path := filepath.Join(data, "projects.json")
	var idx indexFile
	_ = readJSON(path, &idx)
	found := false
	for i := range idx.Projects {
		if idx.Projects[i].ID == m.ID {
			idx.Projects[i] = m
			found = true
			break
		}
	}
	if !found {
		idx.Projects = append(idx.Projects, m)
	}
	return writeJSON(path, indexFile{Projects: idx.Projects})
}

func makeID(canonRoot string) string {
	base := filepath.Base(canonRoot)
	sum := sha256.Sum256([]byte(canonRoot))
	return base + "-" + hex.EncodeToString(sum[:4])
}

func defaultKeyPrefix(name string) string {
	word := strings.Split(name, "-")[0]
	var b strings.Builder
	for _, r := range word {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(unicode.ToUpper(r))
		}
	}
	s := b.String()
	if s == "" {
		return "TASK"
	}
	if len(s) > 8 {
		return s[:8]
	}
	return s
}

// OpenSyncWorkspace returns the sync dir for the project, preferring the
// XDG project directory and falling back to .agent-board in the repo.
func OpenSyncWorkspace(p *Project) (*syncboard.Dir, error) {
	if ws, err := syncboard.Open(p.dir); err == nil && ws.HasRemote() {
		return ws, nil
	}
	repo := filepath.Join(p.Root, syncboard.WorkspaceDir)
	if ws, err := syncboard.Open(repo); err == nil && ws.HasRemote() {
		return ws, nil
	}
	return syncboard.Open(p.dir)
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
