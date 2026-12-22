# Remote connectors

Agent Board can mirror a Kanban board from a remote system. You connect a remote in the **Push…** dialog, **Fetch** a snapshot, **Pull into board** to edit locally, then **Push** after you review the plan.

| Connector | CLI auth | What you enter in **Connect** |
| --- | --- | --- |
| [File](file.md) | none | Path to a JSON snapshot |
| [GitHub](github.md) | `gh auth login` | Repository `owner/repo` |
| [Jira](jira.md) | `acli jira auth login` | Project key (for example `SCRUM`) |

Agent Board does not store API tokens. Jira calls go through [Atlassian CLI](https://developer.atlassian.com/cloud/acli/) (`acli`). GitHub calls go through the [GitHub CLI](https://cli.github.com/) (`gh`).

Shared fetch, pull, and push steps are in [How to review a remote push](../sync.md).