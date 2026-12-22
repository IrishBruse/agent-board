# GitHub connector

The GitHub connector mirrors repository issues on the board.
Columns are driven by issue labels, not GitHub Projects columns.

## Prerequisites

Install the [GitHub CLI](https://cli.github.com/) and log in once on the machine where Agent Board runs:

```sh
gh auth login
```

Agent Board does not store a GitHub token.
Every remote call is `gh …`.

## Connect

1. Open **Push…** in Agent Board.
2. Choose **GitHub** and click **Connect**.
3. Enter the repository as `owner/repo` (for example `acme/my-app`).

## Fetch and columns

**Fetch** runs `gh issue list --repo owner/repo --state all` (up to 200 issues) and writes `upstream.json` in the project's XDG sync directory.
It does not change the board.

Each card key is the issue number with a `#` prefix (for example `#42`).

| Remote signal | Board column |
| --- | --- |
| Issue `state` is `closed` | Done |
| Label `To Do`, `In Progress`, `In Review`, or `Done` | That column (first matching label wins) |
| Open issue with no column label | To Do |

Create these labels on the repository if you rely on columns other than the default **To Do** for open issues:

- `To Do`
- `In Progress`
- `In Review`
- `Done`

After **Pull into board**, drag cards or edit that directory's `working.json`.
The next **Push…** plan lists creates, label or close transitions, and title edits.

## Push behavior

Push runs only from **Push…** after you check **I reviewed this plan**.
`agent-board sync push` does not send anything.

| Plan action | What runs |
| --- | --- |
| Create (`IRREVERSIBLE`) | `gh issue create --repo … --title …` plus `--label <column>` when the card is not **Done** |
| Transition to **Done** | `gh issue close` |
| Transition to another column | `gh issue reopen` if needed, remove other column labels, `gh issue edit --add-label <column>` |
| Retitle | `gh issue edit --title …` |

A create opens a real issue.
You cannot undo that create from Agent Board.

When you move an open issue between columns, Agent Board removes the other column labels (`To Do`, `In Progress`, `In Review`, `Done`) and adds the label for the target column.
Moving to **Done** closes the issue instead of relying on a **Done** label.

## Inspect from the CLI

`agent-board sync status` prints the push plan without sending it.
Opening a card loads `gh issue view <n> --repo … --json title,body,url,state,labels`.
