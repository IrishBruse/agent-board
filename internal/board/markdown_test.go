package board

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMarkdownStoreRoundTrip(t *testing.T) {
	dir := t.TempDir()
	s := NewMarkdownStore(dir, "AGENT")
	item, err := s.Create("Store data in XDG directories", Done)
	if err != nil {
		t.Fatal(err)
	}
	if item.Key != "AGENT-1" {
		t.Fatalf("key %q", item.Key)
	}
	item.Body = "Plan: docs/plans/storage.md"
	item.Labels = []string{"plan"}
	if err := s.Update(item); err != nil {
		t.Fatal(err)
	}
	if err := s.Move("AGENT-1", InProgress); err != nil {
		t.Fatal(err)
	}
	got, err := s.Get("AGENT-1")
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "Store data in XDG directories" || got.Status != InProgress {
		t.Fatalf("%+v", got)
	}
	if got.Body != "Plan: docs/plans/storage.md" || len(got.Labels) != 1 || got.Labels[0] != "plan" {
		t.Fatalf("body/labels %+v", got)
	}
	raw, err := os.ReadFile(filepath.Join(dir, "AGENT-1.md"))
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := splitFrontmatter(raw); err != nil {
		t.Fatal(err)
	}
	next, err := s.Create("Second", ToDo)
	if err != nil {
		t.Fatal(err)
	}
	if next.Key != "AGENT-2" {
		t.Fatalf("next key %q", next.Key)
	}
}

func TestMarkdownStoreArchiveMovesToSubfolder(t *testing.T) {
	dir := t.TempDir()
	s := NewMarkdownStore(dir, "AGENT")
	item, err := s.Create("Archive me", Done)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.SetArchived(item.Key, true); err != nil {
		t.Fatal(err)
	}
	if fileExists(filepath.Join(dir, item.Key+".md")) {
		t.Fatal("active ticket file should be removed")
	}
	archPath := filepath.Join(dir, "archive", item.Key+".md")
	if _, err := os.Stat(archPath); err != nil {
		t.Fatalf("archived file: %v", err)
	}
	got, err := s.Get(item.Key)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Archived {
		t.Fatal("expected archived")
	}
	items := s.List()
	if len(items) != 1 || !items[0].Archived {
		t.Fatalf("list %+v", items)
	}
	if err := s.SetArchived(item.Key, false); err != nil {
		t.Fatal(err)
	}
	if fileExists(archPath) {
		t.Fatal("archived file should be gone")
	}
	if _, err := os.Stat(filepath.Join(dir, item.Key+".md")); err != nil {
		t.Fatal(err)
	}
}

func TestMarkdownStoreDelete(t *testing.T) {
	dir := t.TempDir()
	s := NewMarkdownStore(dir, "AGENT")
	item, err := s.Create("Remove me", ToDo)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, item.Key+".md")
	if err := s.Delete(item.Key); err != nil {
		t.Fatal(err)
	}
	if fileExists(path) {
		t.Fatal("ticket file should be removed")
	}
	if _, err := s.Get(item.Key); err == nil {
		t.Fatal("Get should fail after delete")
	}
}

func TestMarkdownStoreDeleteArchived(t *testing.T) {
	dir := t.TempDir()
	s := NewMarkdownStore(dir, "AGENT")
	item, err := s.Create("Archived remove", ToDo)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.SetArchived(item.Key, true); err != nil {
		t.Fatal(err)
	}
	archPath := filepath.Join(dir, "archive", item.Key+".md")
	if err := s.Delete(item.Key); err != nil {
		t.Fatal(err)
	}
	if fileExists(archPath) {
		t.Fatal("archived ticket file should be removed")
	}
}
