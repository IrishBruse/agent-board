package board

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

type ticketFront struct {
	Key      string   `yaml:"key"`
	Title    string   `yaml:"title"`
	Status   string   `yaml:"status"`
	Labels   []string `yaml:"labels,omitempty"`
	Archived bool     `yaml:"archived,omitempty"`
}

// MarkdownStore reads and writes one frontmatter markdown file per work item.
type MarkdownStore struct {
	dir    string
	prefix string
}

// NewMarkdownStore stores tickets as `<dir>/<KEY>.md`.
func NewMarkdownStore(dir, prefix string) *MarkdownStore {
	if prefix == "" {
		prefix = "TASK"
	}
	return &MarkdownStore{dir: dir, prefix: prefix}
}

func (s *MarkdownStore) List() []Item {
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		return nil
	}
	var items []Item
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
			continue
		}
		item, err := readTicketFile(filepath.Join(s.dir, entry.Name()))
		if err != nil {
			continue
		}
		items = append(items, item)
	}
	sort.Slice(items, func(i, j int) bool {
		return ticketLess(items[i].Key, items[j].Key)
	})
	return items
}

func (s *MarkdownStore) Get(key string) (Item, error) {
	item, err := readTicketFile(s.path(key))
	if err != nil {
		if os.IsNotExist(err) {
			return Item{}, fmt.Errorf("work item not found: %s", key)
		}
		return Item{}, err
	}
	return item, nil
}

func (s *MarkdownStore) Create(title string, status Status) (Item, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return Item{}, fmt.Errorf("title is required")
	}
	if status == "" {
		status = ToDo
	}
	if _, ok := ParseStatus(string(status)); !ok {
		return Item{}, fmt.Errorf("unknown status %q", status)
	}
	if err := os.MkdirAll(s.dir, 0o755); err != nil {
		return Item{}, err
	}
	item := Item{
		Key:    s.nextKey(),
		Title:  title,
		Status: status,
	}
	if err := writeTicketFile(s.path(item.Key), item); err != nil {
		return Item{}, err
	}
	return item, nil
}

func (s *MarkdownStore) Update(item Item) error {
	item.Title = strings.TrimSpace(item.Title)
	if item.Title == "" {
		return fmt.Errorf("title is required")
	}
	status, ok := ParseStatus(string(item.Status))
	if !ok {
		return fmt.Errorf("unknown status %q", item.Status)
	}
	item.Status = status
	if _, err := s.Get(item.Key); err != nil {
		return err
	}
	return writeTicketFile(s.path(item.Key), item)
}

func (s *MarkdownStore) Move(key string, status Status) error {
	item, err := s.Get(key)
	if err != nil {
		return err
	}
	item.Status = status
	return s.Update(item)
}

func (s *MarkdownStore) SetArchived(key string, archived bool) error {
	item, err := s.Get(key)
	if err != nil {
		return err
	}
	item.Archived = archived
	return writeTicketFile(s.path(item.Key), item)
}

func (s *MarkdownStore) path(key string) string {
	return filepath.Join(s.dir, key+".md")
}

func (s *MarkdownStore) nextKey() string {
	max := 0
	prefix := s.prefix + "-"
	for _, item := range s.List() {
		if !strings.HasPrefix(item.Key, prefix) {
			continue
		}
		n, err := strconv.Atoi(strings.TrimPrefix(item.Key, prefix))
		if err == nil && n > max {
			max = n
		}
	}
	return fmt.Sprintf("%s-%d", s.prefix, max+1)
}

func ticketLess(a, b string) bool {
	ap, an, aok := splitKey(a)
	bp, bn, bok := splitKey(b)
	if aok && bok && ap == bp {
		return an < bn
	}
	return a < b
}

func splitKey(key string) (string, int, bool) {
	i := strings.LastIndex(key, "-")
	if i <= 0 || i == len(key)-1 {
		return "", 0, false
	}
	n, err := strconv.Atoi(key[i+1:])
	if err != nil {
		return "", 0, false
	}
	return key[:i], n, true
}

func readTicketFile(path string) (Item, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return Item{}, err
	}
	front, body, err := splitFrontmatter(b)
	if err != nil {
		return Item{}, err
	}
	var meta ticketFront
	if err := yaml.Unmarshal(front, &meta); err != nil {
		return Item{}, err
	}
	key := strings.TrimSpace(meta.Key)
	if key == "" {
		key = strings.TrimSuffix(filepath.Base(path), ".md")
	}
	status, ok := ParseStatus(meta.Status)
	if !ok {
		if strings.TrimSpace(meta.Status) == "" {
			status = ToDo
		} else {
			return Item{}, fmt.Errorf("unknown status %q in %s", meta.Status, path)
		}
	}
	title := strings.TrimSpace(meta.Title)
	if title == "" {
		title = key
	}
	return Item{
		Key:      key,
		Title:    title,
		Body:     strings.TrimSpace(string(body)),
		Labels:   append([]string(nil), meta.Labels...),
		Status:   status,
		Archived: meta.Archived,
	}, nil
}

func writeTicketFile(path string, item Item) error {
	meta := ticketFront{
		Key:      item.Key,
		Title:    item.Title,
		Status:   string(item.Status),
		Labels:   append([]string(nil), item.Labels...),
		Archived: item.Archived,
	}
	front, err := yaml.Marshal(meta)
	if err != nil {
		return err
	}
	var buf bytes.Buffer
	buf.WriteString("---\n")
	buf.Write(front)
	buf.WriteString("---\n")
	if body := strings.TrimSpace(item.Body); body != "" {
		buf.WriteString("\n")
		buf.WriteString(body)
		buf.WriteString("\n")
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, buf.Bytes(), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func splitFrontmatter(b []byte) (front, body []byte, err error) {
	text := strings.ReplaceAll(string(b), "\r\n", "\n")
	if !strings.HasPrefix(text, "---\n") {
		return nil, nil, fmt.Errorf("missing frontmatter")
	}
	rest := text[len("---\n"):]
	end := strings.Index(rest, "\n---\n")
	if end < 0 {
		if strings.HasSuffix(rest, "\n---") {
			return []byte(strings.TrimSuffix(rest, "\n---")), nil, nil
		}
		return nil, nil, fmt.Errorf("unterminated frontmatter")
	}
	return []byte(rest[:end+1]), []byte(rest[end+len("\n---\n"):]), nil
}
