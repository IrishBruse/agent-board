package command

import (
	"bytes"
	"strings"
	"testing"

	"github.com/IrishBruse/agent-board/internal/board"
)

func TestCreateShowEditMove(t *testing.T) {
	store := board.NewMarkdownStore(t.TempDir(), "AGENT")
	var out bytes.Buffer
	if err := Run([]string{"create", "--status", "Done", "--label", "plan", "--body", "See docs/plans/storage.md", "Store data in XDG directories"}, store, &out); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(out.String()); got != "Created AGENT-1" {
		t.Fatalf("create output %q", got)
	}
	out.Reset()
	if err := Run([]string{"show", "AGENT-1"}, store, &out); err != nil {
		t.Fatal(err)
	}
	show := out.String()
	if !strings.Contains(show, "STATUS\tDone") || !strings.Contains(show, "See docs/plans/storage.md") {
		t.Fatalf("show output %q", show)
	}
	out.Reset()
	if err := Run([]string{"edit", "AGENT-1", "--status", "In Progress"}, store, &out); err != nil {
		t.Fatal(err)
	}
	item, err := store.Get("AGENT-1")
	if err != nil {
		t.Fatal(err)
	}
	if item.Status != board.InProgress || item.Body != "See docs/plans/storage.md" {
		t.Fatalf("%+v", item)
	}
	out.Reset()
	if err := Run([]string{"delete", "AGENT-1"}, store, &out); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(out.String()); got != "Deleted AGENT-1" {
		t.Fatalf("delete output %q", got)
	}
	if _, err := store.Get("AGENT-1"); err == nil {
		t.Fatal("card should be gone")
	}
}

func TestArchiveUnarchive(t *testing.T) {
	store := board.NewMarkdownStore(t.TempDir(), "AGENT")
	var out bytes.Buffer
	if err := Run([]string{"create", "--status", "Done", "Archive this plan"}, store, &out); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if err := Run([]string{"archive", "AGENT-1"}, store, &out); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(out.String()); got != "Archived AGENT-1" {
		t.Fatalf("archive output %q", got)
	}
	item, err := store.Get("AGENT-1")
	if err != nil {
		t.Fatal(err)
	}
	if !item.Archived {
		t.Fatal("card should be archived")
	}
	out.Reset()
	if err := Run([]string{"list"}, store, &out); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "AGENT-1") {
		t.Fatalf("list still shows archived card: %q", out.String())
	}
	out.Reset()
	if err := Run([]string{"show", "AGENT-1"}, store, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "ARCHIVED\ttrue") {
		t.Fatalf("show output %q", out.String())
	}
	out.Reset()
	if err := Run([]string{"unarchive", "AGENT-1"}, store, &out); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(out.String()); got != "Unarchived AGENT-1" {
		t.Fatalf("unarchive output %q", got)
	}
	item, err = store.Get("AGENT-1")
	if err != nil {
		t.Fatal(err)
	}
	if item.Archived {
		t.Fatal("card should be active again")
	}
}
