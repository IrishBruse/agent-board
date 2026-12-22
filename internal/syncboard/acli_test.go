package syncboard

import "testing"

func TestParseAcliSearch(t *testing.T) {
	out := []byte("✓ done\n" + `{
	  "issues": [
	    {"key": "SCRUM-1", "fields": {"summary": "Add MCP", "status": {"name": "In Progress"}, "labels": ["Integration"]}}
	  ]
	}`)
	snap, err := parseAcliSearch(out)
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

func TestFetchJiraUsesAcli(t *testing.T) {
	prev := runACLI
	t.Cleanup(func() { runACLI = prev })
	var got []string
	runACLI = func(args []string) ([]byte, error) {
		got = args
		return []byte(`{"issues":[{"key":"SCRUM-2","fields":{"summary":"B","status":{"name":"Done"}}}]}`), nil
	}
	snap, err := fetchJira(RemoteConfig{Type: "jira", Project: "SCRUM"})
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
