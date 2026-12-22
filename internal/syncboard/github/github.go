package github

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"strconv"
	"strings"

	"github.com/IrishBruse/agent-board/internal/syncboard"
	"github.com/IrishBruse/agent-board/internal/syncboard/util"
)

func init() { syncboard.Register(remote{}) }

type remote struct{}

func (remote) Type() string        { return "github" }
func (remote) DisplayName() string { return "GitHub" }
func (remote) ConnectHint() string {
	return "Log in once on this machine with gh auth login."
}
func (remote) ConnectFields() []syncboard.ConnectField {
	return []syncboard.ConnectField{{
		Key: "repo", Label: "Repository", Placeholder: "owner/repo",
	}}
}
func (remote) PushNote() string {
	return "GitHub uses gh. Columns map to labels (To Do, In Progress, In Review, Done). Closed issues are Done."
}

func (remote) BuildConfig(fields map[string]string) (syncboard.RemoteConfig, error) {
	repo := strings.TrimSpace(fields["repo"])
	if repo == "" {
		return syncboard.RemoteConfig{}, fmt.Errorf("github needs owner/repo")
	}
	if !strings.Contains(repo, "/") {
		return syncboard.RemoteConfig{}, fmt.Errorf("repository must be owner/repo")
	}
	return syncboard.RemoteConfig{Type: "github", Repo: repo}, nil
}

func (remote) Fetch(cfg syncboard.RemoteConfig) (syncboard.Snapshot, error) {
	return fetch(cfg)
}

func (remote) Push(cfg syncboard.RemoteConfig, changes []syncboard.Change, working syncboard.Snapshot) (syncboard.Snapshot, error) {
	return push(cfg, changes, working)
}

func (r remote) View(cfg syncboard.RemoteConfig, key string) (syncboard.Ticket, error) {
	return viewIssue(cfg, key)
}

// RunGH runs the GitHub CLI. Tests replace it.
var RunGH = func(args []string) ([]byte, error) {
	cmd := exec.Command("gh", args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		if _, lookErr := exec.LookPath("gh"); lookErr != nil {
			return nil, fmt.Errorf("gh is not on PATH (install GitHub CLI, then run gh auth login)")
		}
		return nil, fmt.Errorf("gh %s: %s", strings.Join(args, " "), util.Truncate(out))
	}
	return out, nil
}

var columnLabels = []string{"To Do", "In Progress", "In Review", "Done"}

func fetch(cfg syncboard.RemoteConfig) (syncboard.Snapshot, error) {
	if cfg.Repo == "" {
		return syncboard.Snapshot{}, fmt.Errorf("github remote needs owner/repo")
	}
	out, err := RunGH([]string{
		"issue", "list",
		"--repo", cfg.Repo,
		"--state", "all",
		"--json", "number,title,labels,state",
		"--limit", "200",
	})
	if err != nil {
		return syncboard.Snapshot{}, err
	}
	return parseList(out)
}

func parseList(out []byte) (syncboard.Snapshot, error) {
	raw := util.JSONPayload(out)
	var issues []ghIssue
	if err := json.Unmarshal(raw, &issues); err != nil {
		return syncboard.Snapshot{}, fmt.Errorf("gh issue list JSON: %w: %s", err, util.Truncate(out))
	}
	var snap syncboard.Snapshot
	for _, issue := range issues {
		labels := make([]string, 0, len(issue.Labels))
		for _, l := range issue.Labels {
			labels = append(labels, l.Name)
		}
		snap.Cards = append(snap.Cards, syncboard.Card{
			Key:    issueKey(issue.Number),
			Title:  issue.Title,
			Status: columnForIssue(issue.State, labels),
			Labels: labels,
		})
	}
	return snap, nil
}

type ghIssue struct {
	Number int    `json:"number"`
	Title  string `json:"title"`
	State  string `json:"state"`
	Labels []struct {
		Name string `json:"name"`
	} `json:"labels"`
}

func issueKey(number int) string { return "#" + strconv.Itoa(number) }

func parseIssueKey(key string) (int, error) {
	key = strings.TrimSpace(key)
	key = strings.TrimPrefix(key, "#")
	n, err := strconv.Atoi(key)
	if err != nil || n < 1 {
		return 0, fmt.Errorf("invalid github issue key %q", key)
	}
	return n, nil
}

func columnForIssue(state string, labels []string) string {
	if strings.EqualFold(state, "closed") {
		return "Done"
	}
	for _, label := range labels {
		if status, ok := labelToColumn(label); ok {
			return status
		}
	}
	return "To Do"
}

func labelToColumn(name string) (string, bool) {
	switch strings.TrimSpace(name) {
	case "To Do", "In Progress", "In Review", "Done":
		return name, true
	default:
		return "", false
	}
}

func push(cfg syncboard.RemoteConfig, changes []syncboard.Change, working syncboard.Snapshot) (syncboard.Snapshot, error) {
	if cfg.Repo == "" {
		return syncboard.Snapshot{}, fmt.Errorf("github remote needs owner/repo")
	}
	published := working
	for _, change := range changes {
		idx := -1
		for i := range published.Cards {
			if published.Cards[i].Key == change.Key {
				idx = i
				break
			}
		}
		if idx < 0 {
			return syncboard.Snapshot{}, fmt.Errorf("missing card %s", change.Key)
		}
		card := published.Cards[idx]
		switch change.Action {
		case "create":
			key, err := createIssue(cfg.Repo, card)
			if err != nil {
				return syncboard.Snapshot{}, err
			}
			published.Cards[idx].Key = key
			published.Cards[idx].Local = false
		case "transition":
			if err := transitionIssue(cfg.Repo, card); err != nil {
				return syncboard.Snapshot{}, err
			}
		case "retitle":
			if err := retitleIssue(cfg.Repo, card); err != nil {
				return syncboard.Snapshot{}, err
			}
		default:
			return syncboard.Snapshot{}, fmt.Errorf("unknown action %s", change.Action)
		}
	}
	for i := range published.Cards {
		published.Cards[i].Local = false
	}
	return published, nil
}

func createIssue(repo string, card syncboard.Card) (string, error) {
	args := []string{
		"issue", "create",
		"--repo", repo,
		"--title", card.Title,
		"--json", "number",
	}
	if card.Status != "Done" && card.Status != "" {
		args = append(args, "--label", card.Status)
	}
	out, err := RunGH(args)
	if err != nil {
		return "", err
	}
	raw := util.JSONPayload(out)
	var created struct {
		Number int `json:"number"`
	}
	if err := json.Unmarshal(raw, &created); err != nil || created.Number < 1 {
		return "", fmt.Errorf("gh create returned no issue number: %s", util.Truncate(out))
	}
	return issueKey(created.Number), nil
}

func retitleIssue(repo string, card syncboard.Card) error {
	num, err := parseIssueKey(card.Key)
	if err != nil {
		return err
	}
	_, err = RunGH([]string{
		"issue", "edit", strconv.Itoa(num),
		"--repo", repo,
		"--title", card.Title,
	})
	return err
}

func viewIssue(cfg syncboard.RemoteConfig, key string) (syncboard.Ticket, error) {
	if cfg.Repo == "" {
		return syncboard.Ticket{}, fmt.Errorf("github remote needs owner/repo")
	}
	num, err := parseIssueKey(key)
	if err != nil {
		return syncboard.Ticket{}, err
	}
	out, err := RunGH([]string{
		"issue", "view", strconv.Itoa(num),
		"--repo", cfg.Repo,
		"--json", "title,body,url,state,labels",
	})
	if err != nil {
		return syncboard.Ticket{}, err
	}
	return parseIssueView(key, out)
}

func parseIssueView(key string, out []byte) (syncboard.Ticket, error) {
	raw := util.JSONPayload(out)
	var issue struct {
		Title  string `json:"title"`
		Body   string `json:"body"`
		URL    string `json:"url"`
		State  string `json:"state"`
		Labels []struct {
			Name string `json:"name"`
		} `json:"labels"`
	}
	if err := json.Unmarshal(raw, &issue); err != nil {
		return syncboard.Ticket{}, fmt.Errorf("gh issue view JSON: %w: %s", err, util.Truncate(out))
	}
	labels := make([]string, 0, len(issue.Labels))
	for _, l := range issue.Labels {
		labels = append(labels, l.Name)
	}
	status := columnForIssue(issue.State, labels)
	body := NormalizeIssueBody(strings.TrimSpace(issue.Body))
	if body == "" {
		body = "(No description)"
	}
	return syncboard.Ticket{
		Key:    key,
		Title:  issue.Title,
		Body:   body,
		URL:    issue.URL,
		Status: status,
		Labels: labels,
	}, nil
}

func transitionIssue(repo string, card syncboard.Card) error {
	num, err := parseIssueKey(card.Key)
	if err != nil {
		return err
	}
	if card.Status == "Done" {
		_, err = RunGH([]string{"issue", "close", strconv.Itoa(num), "--repo", repo})
		return err
	}
	_, err = RunGH([]string{"issue", "reopen", strconv.Itoa(num), "--repo", repo})
	if err != nil && !strings.Contains(strings.ToLower(err.Error()), "already open") {
		return err
	}
	for _, col := range columnLabels {
		if col == card.Status {
			continue
		}
		_, _ = RunGH([]string{
			"issue", "edit", strconv.Itoa(num),
			"--repo", repo,
			"--remove-label", col,
		})
	}
	if card.Status != "" {
		_, err = RunGH([]string{
			"issue", "edit", strconv.Itoa(num),
			"--repo", repo,
			"--add-label", card.Status,
		})
	}
	return err
}