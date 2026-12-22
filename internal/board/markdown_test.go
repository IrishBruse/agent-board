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
