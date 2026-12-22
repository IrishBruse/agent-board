package syncboard_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	_ "github.com/IrishBruse/agent-board/internal/syncboard/github"

	"github.com/IrishBruse/agent-board/internal/syncboard"
)

func TestFetchAndPullNSMBUIssues(t *testing.T) {
	if _, err := exec.LookPath("gh"); err != nil {
		t.Skip("gh not installed")
	}
	root := os.Getenv("LOCALBOARD_LIVE_ROOT")
	if root == "" {
		root = filepath.Join("/home/econn/git/nsmbu-recomp", ".agent-board")
	}
	ws, err := syncboard.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	cfg := syncboard.RemoteConfig{Type: "github", Repo: "nsmbu-recomp/nsmbu-recomp"}
	if err := ws.SaveRemote(cfg); err != nil {
		t.Fatal(err)
	}
	if err := ws.FetchAndPull(); err != nil {
		t.Fatal(err)
	}
	up, err := ws.LoadUpstream()
	if err != nil {
		t.Fatal(err)
	}
	if len(up.Cards) < 1 {
		t.Fatalf("expected issues, got %d cards", len(up.Cards))
	}
	work, err := ws.LoadWorking()
	if err != nil {
		t.Fatal(err)
	}
	if len(work.Cards) != len(up.Cards) {
		t.Fatalf("working %d upstream %d", len(work.Cards), len(up.Cards))
	}
	t.Logf("pulled %d issues; first key=%s title=%q", len(work.Cards), work.Cards[0].Key, work.Cards[0].Title)
}

func TestViewTicketNSMBU(t *testing.T) {
	if _, err := exec.LookPath("gh"); err != nil {
		t.Skip("gh not installed")
	}
	root := os.Getenv("LOCALBOARD_LIVE_ROOT")
	if root == "" {
		root = filepath.Join("/home/econn/git/nsmbu-recomp", ".agent-board")
	}
	ws, err := syncboard.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	ticket, err := ws.ViewTicket("#144")
	if err != nil {
		t.Fatal(err)
	}
	if ticket.Title == "" || ticket.Body == "" || ticket.URL == "" {
		t.Fatalf("%+v", ticket)
	}
	t.Logf("view %s: %d byte body", ticket.Title, len(ticket.Body))
}