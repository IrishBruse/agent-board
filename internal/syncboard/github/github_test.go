package github

import (
	"testing"

	"github.com/IrishBruse/agent-board/internal/syncboard"
)

func TestParseList(t *testing.T) {
	out := []byte(`[
	  {"number": 12, "title": "Ship sync", "state": "OPEN", "labels": [{"name": "In Progress"}]}
	]`)
	snap, err := parseList(out)
	if err != nil {
		t.Fatal(err)
	}
	if len(snap.Cards) != 1 || snap.Cards[0].Key != "#12" || snap.Cards[0].Status != "In Progress" {
		t.Fatalf("%+v", snap.Cards)
	}
}

func TestColumnForIssueClosed(t *testing.T) {
	if got := columnForIssue("closed", nil); got != "Done" {
		t.Fatalf("got %q", got)
	}
}

func TestParseIssueView(t *testing.T) {
	out := []byte(`{"title":"Bug","body":"Details here","url":"https://github.com/o/r/issues/1","state":"OPEN","labels":[]}`)
	ticket, err := parseIssueView("#1", out)
	if err != nil {
		t.Fatal(err)
	}
	if ticket.Body != "Details here" || ticket.URL == "" {
		t.Fatalf("%+v", ticket)
	}
}

func TestFetchUsesGH(t *testing.T) {
	prev := RunGH
	t.Cleanup(func() { RunGH = prev })
	var got []string
	RunGH = func(args []string) ([]byte, error) {
		got = args
		return []byte(`[{"number":3,"title":"A","state":"open","labels":[]}]`), nil
	}
	snap, err := fetch(syncboard.RemoteConfig{Type: "github", Repo: "acme/app"})
	if err != nil {
		t.Fatal(err)
	}
	if len(snap.Cards) != 1 || snap.Cards[0].Key != "#3" {
		t.Fatalf("%+v", snap.Cards)
	}
	if len(got) < 3 || got[0] != "issue" || got[1] != "list" {
		t.Fatalf("args %v", got)
	}
}