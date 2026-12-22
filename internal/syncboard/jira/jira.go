package jira

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"regexp"
	"strings"

	"github.com/IrishBruse/agent-board/internal/syncboard"
	"github.com/IrishBruse/agent-board/internal/syncboard/util"
)

func init() { syncboard.Register(remote{}) }

type remote struct{}

func (remote) Type() string        { return "jira" }
func (remote) DisplayName() string { return "Jira" }
func (remote) ConnectHint() string {
	return "Log in once on this machine with acli jira auth login."
}
func (remote) ConnectFields() []syncboard.ConnectField {
	return []syncboard.ConnectField{{
		Key: "project", Label: "Project key", Placeholder: "SCRUM",
	}}
}
func (remote) PushNote() string {
	return "Jira uses acli. The board CLI cannot push."
}

func (remote) BuildConfig(fields map[string]string) (syncboard.RemoteConfig, error) {
	project := strings.TrimSpace(fields["project"])
	if project == "" {
		return syncboard.RemoteConfig{}, fmt.Errorf("jira needs a project key")
	}
	return syncboard.RemoteConfig{Type: "jira", Project: project}, nil
}

func (remote) Fetch(cfg syncboard.RemoteConfig) (syncboard.Snapshot, error) {
	return fetch(cfg)
}

func (remote) Push(cfg syncboard.RemoteConfig, changes []syncboard.Change, working syncboard.Snapshot) (syncboard.Snapshot, error) {
	return push(cfg, changes, working)
}

func (remote) View(cfg syncboard.RemoteConfig, key string) (syncboard.Ticket, error) {
	return viewWorkitem(key)
}

// RunACLI runs the Atlassian CLI. Tests replace it.
var RunACLI = func(args []string) ([]byte, error) {
	cmd := exec.Command("acli", args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		if _, lookErr := exec.LookPath("acli"); lookErr != nil {
			return nil, fmt.Errorf("acli is not on PATH (install Atlassian CLI, then run acli jira auth login)")
		}
		return nil, fmt.Errorf("acli %s: %s", strings.Join(args, " "), util.Truncate(out))
	}
	return out, nil
}

func viewWorkitem(key string) (syncboard.Ticket, error) {
	out, err := RunACLI([]string{"jira", "workitem", "view", key, "--json"})
	if err != nil {
		return syncboard.Ticket{}, err
	}
	return parseWorkitemView(key, out)
}

func parseWorkitemView(key string, out []byte) (syncboard.Ticket, error) {
	raw := util.JSONPayload(out)
	var issue jiraIssue
	if err := json.Unmarshal(raw, &issue); err != nil {
		var wrap struct {
			Issues []jiraIssue `json:"issues"`
		}
		if err2 := json.Unmarshal(raw, &wrap); err2 != nil || len(wrap.Issues) == 0 {
			return syncboard.Ticket{}, fmt.Errorf("acli view JSON: %w: %s", err, util.Truncate(out))
		}
		issue = wrap.Issues[0]
	}
	labels := append([]string(nil), issue.Fields.Labels...)
	status := mapStatus(issue.Fields.Status.Name)
	body := strings.TrimSpace(issue.Fields.Description)
	if body == "" {
		body = "(No description)"
	}
	return syncboard.Ticket{
		Key:    key,
		Title:  issue.Fields.Summary,
		Body:   body,
		URL:    "",
		Status: status,
		Labels: labels,
	}, nil
}

func fetch(cfg syncboard.RemoteConfig) (syncboard.Snapshot, error) {
	if cfg.Project == "" {
		return syncboard.Snapshot{}, fmt.Errorf("jira remote needs a project key")
	}
	jql := "project = " + cfg.Project + " ORDER BY key"
	out, err := RunACLI([]string{
		"jira", "workitem", "search",
		"--jql", jql,
		"--fields", "key,summary,status,labels",
		"--paginate",
		"--json",
	})
	if err != nil {
		return syncboard.Snapshot{}, err
	}
	return parseSearch(out)
}

func push(cfg syncboard.RemoteConfig, changes []syncboard.Change, working syncboard.Snapshot) (syncboard.Snapshot, error) {
	if cfg.Project == "" {
		return syncboard.Snapshot{}, fmt.Errorf("jira remote needs a project key")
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
			key, err := create(cfg.Project, card)
			if err != nil {
				return syncboard.Snapshot{}, err
			}
			published.Cards[idx].Key = key
			published.Cards[idx].Local = false
		case "transition":
			if err := transition(card); err != nil {
				return syncboard.Snapshot{}, err
			}
		case "retitle":
			if err := retitle(card); err != nil {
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

func create(project string, card syncboard.Card) (string, error) {
	out, err := RunACLI([]string{
		"jira", "workitem", "create",
		"--project", project,
		"--summary", card.Title,
		"--type", "Task",
		"--json",
	})
	if err != nil {
		return "", err
	}
	return parseCreatedKey(out)
}

func transition(card syncboard.Card) error {
	_, err := RunACLI([]string{
		"jira", "workitem", "transition",
		"--key", card.Key,
		"--status", card.Status,
		"--yes",
		"--json",
	})
	return err
}

func retitle(card syncboard.Card) error {
	_, err := RunACLI([]string{
		"jira", "workitem", "edit",
		"--key", card.Key,
		"--summary", card.Title,
		"--yes",
		"--json",
	})
	return err
}

func parseSearch(out []byte) (syncboard.Snapshot, error) {
	raw := util.JSONPayload(out)
	var parsed jiraSearchResponse
	if err := json.Unmarshal(raw, &parsed); err != nil {
		var issues []jiraIssue
		if err2 := json.Unmarshal(raw, &issues); err2 != nil {
			return syncboard.Snapshot{}, fmt.Errorf("acli search JSON: %w: %s", err, util.Truncate(out))
		}
		parsed.Issues = issues
	}
	var snap syncboard.Snapshot
	for _, issue := range parsed.Issues {
		snap.Cards = append(snap.Cards, syncboard.Card{
			Key:    issue.Key,
			Title:  issue.Fields.Summary,
			Status: mapStatus(issue.Fields.Status.Name),
			Labels: issue.Fields.Labels,
		})
	}
	return snap, nil
}

type jiraIssue struct {
	Key    string `json:"key"`
	Fields struct {
		Summary     string `json:"summary"`
		Description string `json:"description"`
		Status      struct {
			Name string `json:"name"`
		} `json:"status"`
		Labels []string `json:"labels"`
	} `json:"fields"`
}

type jiraSearchResponse struct {
	Issues []jiraIssue `json:"issues"`
}

var issueKeyPattern = regexp.MustCompile(`[A-Z][A-Z0-9]+-\d+`)

func parseCreatedKey(out []byte) (string, error) {
	raw := util.JSONPayload(out)
	var obj map[string]any
	if json.Unmarshal(raw, &obj) == nil {
		if key, ok := obj["key"].(string); ok && key != "" {
			return key, nil
		}
		if issues, ok := obj["issues"].([]any); ok && len(issues) > 0 {
			if first, ok := issues[0].(map[string]any); ok {
				if key, ok := first["key"].(string); ok && key != "" {
					return key, nil
				}
			}
		}
	}
	if m := issueKeyPattern.Find(out); m != nil {
		return string(m), nil
	}
	return "", fmt.Errorf("acli create returned no issue key: %s", util.Truncate(out))
}

func mapStatus(name string) string {
	switch strings.ToLower(name) {
	case "to do", "todo", "open":
		return "To Do"
	case "in progress":
		return "In Progress"
	case "in review", "review":
		return "In Review"
	case "done", "closed":
		return "Done"
	default:
		return name
	}
}