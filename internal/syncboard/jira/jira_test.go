package jira

import (
	"testing"

	"github.com/IrishBruse/agent-board/internal/syncboard"
)

func TestParseSearch(t *testing.T) {
	out := []byte("✓ done\n" + `{
	  "issues": [
	    {"key": "SCRUM-1", "fields": {"summary": "Add MCP", "status": {"name": "In Progress"}, "labels": ["Integration"]}}
	  ]
	}`)
	snap, err := parseSearch(out)
	if err != nil {
		t.Fatal(err)
	}
	if len(snap.Cards) != 1 || snap.Cards[0].Key != "SCRUM-1" || snap.Cards[0].Status != "In Progress" {
		t.Fatalf("%+v", snap.Cards)
	}
}

func TestParseCreatedKey(t *testing.T) {
	key, err := parseCreatedKey([]byte(`{"key":"SCRUM-40"}`))
	if err != nil || key != "SCRUM-40" {
		t.Fatalf("key %q err %v", key, err)
	}
}

func TestFetchUsesAcli(t *testing.T) {
	prev := RunACLI
	t.Cleanup(func() { RunACLI = prev })
	var got []string
	RunACLI = func(args []string) ([]byte, error) {
		got = args
		return []byte(`{"issues":[{"key":"SCRUM-2","fields":{"summary":"B","status":{"name":"Done"}}}]}`), nil
	}
	snap, err := fetch(syncboard.RemoteConfig{Type: "jira", Project: "SCRUM"})
	if err != nil {
		t.Fatal(err)
	}
	if len(snap.Cards) != 1 || snap.Cards[0].Status != "Done" {
		t.Fatalf("%+v", snap.Cards)
	}
	if len(got) < 4 || got[0] != "jira" || got[1] != "workitem" || got[2] != "search" {
		t.Fatalf("args %v", got)
	}
}