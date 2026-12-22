package syncboard

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
)

// runACLI runs the Atlassian CLI. Tests replace it.
var runACLI = func(args []string) ([]byte, error) {
	cmd := exec.Command("acli", args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		if _, lookErr := exec.LookPath("acli"); lookErr != nil {
			return nil, fmt.Errorf("acli is not on PATH (install Atlassian CLI, then run acli jira auth login)")
		}
		return nil, fmt.Errorf("acli %s: %s", strings.Join(args, " "), truncate(out))
	}
	return out, nil
}

func fetchJira(cfg RemoteConfig) (Snapshot, error) {
	if cfg.Project == "" {
		return Snapshot{}, fmt.Errorf("jira remote needs a project key")
	}
	jql := "project = " + cfg.Project + " ORDER BY key"
	out, err := runACLI([]string{
		"jira", "workitem", "search",
		"--jql", jql,
		"--fields", "key,summary,status,labels",
		"--paginate",
		"--json",
	})
	if err != nil {
		return Snapshot{}, err
	}
	return parseAcliSearch(out)
}

func pushJira(cfg RemoteConfig, changes []Change, working Snapshot) (Snapshot, error) {
	if cfg.Project == "" {
		return Snapshot{}, fmt.Errorf("jira remote needs a project key")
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
			return Snapshot{}, fmt.Errorf("missing card %s", change.Key)
		}
		card := published.Cards[idx]
		switch change.Action {
		case "create":
			key, err := acliCreate(cfg.Project, card)
			if err != nil {
				return Snapshot{}, err
			}
			published.Cards[idx].Key = key
			published.Cards[idx].Local = false
		case "transition":
			if err := acliTransition(card); err != nil {
				return Snapshot{}, err
			}
		case "retitle":
			if err := acliRetitle(card); err != nil {
				return Snapshot{}, err
			}
		default:
			return Snapshot{}, fmt.Errorf("unknown action %s", change.Action)
		}
	}
	for i := range published.Cards {
		published.Cards[i].Local = false
	}
	return published, nil
}

func acliCreate(project string, card Card) (string, error) {
	out, err := runACLI([]string{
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

func acliTransition(card Card) error {
	_, err := runACLI([]string{
		"jira", "workitem", "transition",
		"--key", card.Key,
		"--status", card.Status,
		"--yes",
		"--json",
	})
	return err
}

func acliRetitle(card Card) error {
	_, err := runACLI([]string{
		"jira", "workitem", "edit",
		"--key", card.Key,
		"--summary", card.Title,
		"--yes",
		"--json",
	})
	return err
}

func parseAcliSearch(out []byte) (Snapshot, error) {
	raw := jsonPayload(out)
	var parsed jiraSearchResponse
	if err := json.Unmarshal(raw, &parsed); err != nil {
		var issues []jiraIssue
		if err2 := json.Unmarshal(raw, &issues); err2 != nil {
			return Snapshot{}, fmt.Errorf("acli search JSON: %w: %s", err, truncate(out))
		}
		parsed.Issues = issues
	}
	var snap Snapshot
	for _, issue := range parsed.Issues {
		snap.Cards = append(snap.Cards, Card{
			Key:    issue.Key,
			Title:  issue.Fields.Summary,
			Status: mapJiraStatus(issue.Fields.Status.Name),
			Labels: issue.Fields.Labels,
		})
	}
	return snap, nil
}

type jiraIssue struct {
	Key    string `json:"key"`
	Fields struct {
		Summary string `json:"summary"`
		Status  struct {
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
	raw := jsonPayload(out)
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
	return "", fmt.Errorf("acli create returned no issue key: %s", truncate(out))
}

func jsonPayload(out []byte) []byte {
	startObj := bytes.IndexByte(out, '{')
	startArr := bytes.IndexByte(out, '[')
	switch {
	case startObj >= 0 && (startArr < 0 || startObj < startArr):
		return out[startObj:]
	case startArr >= 0:
		return out[startArr:]
	default:
		return out
	}
}

func mapJiraStatus(name string) string {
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

func truncate(b []byte) string {
	s := strings.TrimSpace(string(b))
	if len(s) > 240 {
		return s[:240]
	}
	return s
}
