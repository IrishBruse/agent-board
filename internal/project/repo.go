package project

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/IrishBruse/agent-board/internal/syncboard"
)

// RepoProjectJSON is project settings inside .agent-board/.
const RepoProjectJSON = "project.json"

type repoFile struct {
	Name      string `json:"name"`
	KeyPrefix string `json:"keyPrefix"`
}

func repoWorkspace(root string) string {
	return filepath.Join(root, syncboard.WorkspaceDir)
}

func repoConfigPath(root string) string {
	return filepath.Join(repoWorkspace(root), RepoProjectJSON)
}

// UsesRepoConfig reports whether project settings are stored in the repo.
func (p *Project) UsesRepoConfig() bool {
	return p.HasTicketFiles()
}

// RepoConfigPath is <root>/.agent-board/project.json when ticket markdown is enabled.
func (p *Project) RepoConfigPath() string {
	return repoConfigPath(p.Root)
}

// LoadRepoConfig reads repo-level settings. Missing file is not an error.
func LoadRepoConfig(root string) (repoFile, error) {
	path := repoConfigPath(root)
	var rf repoFile
	if err := readJSON(path, &rf); err != nil {
		if os.IsNotExist(err) {
			if legacy, err := loadLegacyRepoConfigFile(root); err != nil {
				return repoFile{}, err
			} else if legacy.Name != "" || legacy.KeyPrefix != "" {
				return legacy, nil
			}
			return repoFile{}, nil
		}
		return repoFile{}, err
	}
	return rf, nil
}

func loadLegacyRepoConfigFile(root string) (repoFile, error) {
	path := filepath.Join(root, syncboard.WorkspaceDir)
	var rf repoFile
	if err := readJSON(path, &rf); err != nil {
		if os.IsNotExist(err) {
			return repoFile{}, nil
		}
		st, statErr := os.Stat(path)
		if statErr == nil && st.IsDir() {
			return repoFile{}, nil
		}
		return repoFile{}, err
	}
	return rf, nil
}

func writeRepoConfig(root string, rf repoFile) error {
	if err := os.MkdirAll(repoWorkspace(root), 0o755); err != nil {
		return err
	}
	return writeJSON(repoConfigPath(root), rf)
}

// EnsureRepoConfig writes .agent-board/project.json from current meta when tickets exist.
func (p *Project) EnsureRepoConfig() error {
	if !p.UsesRepoConfig() {
		return nil
	}
	if _, err := os.Stat(p.RepoConfigPath()); err == nil {
		return nil
	} else if !os.IsNotExist(err) {
		return err
	}
	return writeRepoConfig(p.Root, metaToRepo(p.Meta))
}

func migrateRepoLayout(root string) error {
	legacyTickets := filepath.Join(root, "tickets")
	nextTickets := filepath.Join(repoWorkspace(root), "tickets")
	if st, err := os.Stat(legacyTickets); err == nil && st.IsDir() {
		if _, err := os.Stat(nextTickets); os.IsNotExist(err) {
			if err := os.MkdirAll(repoWorkspace(root), 0o755); err != nil {
				return err
			}
			if err := os.Rename(legacyTickets, nextTickets); err != nil {
				return err
			}
		}
	}
	if legacy := filepath.Join(root, syncboard.WorkspaceDir); isRepoConfigJSONFile(legacy) {
		rf, err := loadLegacyRepoConfigFile(root)
		if err != nil {
			return err
		}
		if rf.Name != "" || rf.KeyPrefix != "" {
			if err := writeRepoConfig(root, rf); err != nil {
				return err
			}
		}
		if err := os.Remove(legacy); err != nil {
			return err
		}
	}
	return nil
}

func isRepoConfigJSONFile(path string) bool {
	st, err := os.Stat(path)
	if err != nil || st.IsDir() {
		return false
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	var rf repoFile
	return json.Unmarshal(b, &rf) == nil && (rf.Name != "" || rf.KeyPrefix != "")
}

func mergeRepoIntoMeta(m Meta, rf repoFile) Meta {
	if n := strings.TrimSpace(rf.Name); n != "" {
		m.Name = n
	}
	if k := normalizeKeyPrefix(rf.KeyPrefix); k != "" {
		m.KeyPrefix = k
	}
	return m
}

func metaToRepo(m Meta) repoFile {
	return repoFile{Name: m.Name, KeyPrefix: m.KeyPrefix}
}

// SaveSettings updates display name and key prefix in XDG state and the repo project.json.
func (p *Project) SaveSettings(name, keyPrefix string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("name is required")
	}
	keyPrefix = normalizeKeyPrefix(keyPrefix)
	if keyPrefix == "" {
		return fmt.Errorf("key prefix is required")
	}
	p.Name = name
	p.KeyPrefix = keyPrefix
	projPath := filepath.Join(p.Dir(), "project.json")
	if err := writeJSON(projPath, p.Meta); err != nil {
		return err
	}
	if err := upsertIndex(p.Meta); err != nil {
		return err
	}
	if p.UsesRepoConfig() {
		if err := writeRepoConfig(p.Root, metaToRepo(p.Meta)); err != nil {
			return err
		}
	}
	return nil
}

func normalizeKeyPrefix(s string) string {
	s = strings.TrimSpace(s)
	var b strings.Builder
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(unicode.ToUpper(r))
		}
	}
	out := b.String()
	if len(out) > 8 {
		return out[:8]
	}
	return out
}
