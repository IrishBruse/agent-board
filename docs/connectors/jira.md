# Jira connector

The Jira connector keeps the board in sync with issues in one Jira Cloud project.
Status columns on the board map to Jira workflow status names.

## Prerequisites

Install [Atlassian CLI](https://developer.atlassian.com/cloud/acli/) and log in once on the machine where Agent Board runs:

```sh
acli jira auth login
```

Agent Board never reads a Jira API token from disk.
Every remote call is `acli jira …`.

## Connect

1. Open **Push…** in Agent Board.
2. Choose **Jira** and click **Connect**.
3. Enter the **Project key** (for example `SCRUM`).

## Fetch and columns

**Fetch** runs JQL `project = <key> ORDER BY key` and loads `key`, summary, status, and labels for each issue into `upstream.json` in the project's XDG sync directory.
It does not change the board.

Jira status names map to board columns as follows:

| Jira status (case-insensitive) | Board column |
| --- | --- |
| To Do, Todo, Open | To Do |
| In Progress | In Progress |
| In Review, Review | In Review |
| Done, Closed | Done |
| Anything else | Same name as in Jira |

After **Pull into board**, drag cards in the UI or use `agent-board move` against that directory's `working.json`.
The next **Push…** plan lists transitions, title edits, and new cards.

## Push behavior

Push runs only from the **Push…** dialog after you check **I reviewed this plan**.
`agent-board sync push` does not send anything.

| Plan action | What runs |
| --- | --- |
| Create (`IRREVERSIBLE`) | `acli jira workitem create --project … --summary … --type Task` |
| Transition | `acli jira workitem transition --key … --status <column name> --yes` |
| Retitle | `acli jira workitem edit --key … --summary … --yes` |

A create adds a real Jira work item.
You cannot undo that create from Agent Board.
Status and title changes can be pushed again if the remote allows it.

Your Jira workflow must expose status names that match the board column you drag to (or the mapped names above on fetch).
If a transition is invalid in Jira, push fails with the `acli` error.

## Inspect from the CLI

`agent-board sync status` prints the same push plan and does not send it.
Opening a card in the board can load details with `acli jira workitem view <key> --json`.
