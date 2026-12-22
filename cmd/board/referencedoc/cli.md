# Board CLI reference

<!-- Embedded at cmd/board/referencedoc/cli.md — run `just sync-cli-doc` after edits. -->

The `board` command lists work items and moves them between Kanban columns. It uses the same status names as the Agent Board desktop app.

## Run the CLI

From this repository:

```sh
go run ./cmd/board list
go run ./cmd/board move SCRUM-8 "In Review"
```

Install into `GOBIN` or `GOPATH/bin`:

```sh
go install ./cmd/board
board list
```

`go run ./cmd/agent-board list` and `go run ./cmd/agent-board move …` still work. They call the same board logic. Prefer `board` in scripts and for agents.

## Commands

### `board list`

Prints every work item as a tab-separated table:

```text
KEY     STATUS       TITLE
SCRUM-8 In Progress  Add MCP
```

No flags. Exit code 0 on success.

### `board move <key> <status>`

Changes the column for `key`. Prints one line:

```text
Moved SCRUM-8 to In Review
```

`<status>` accepts the column title or the same words with hyphens (`In-Review`).

| Status | Column |
| --- | --- |
| `To Do` | First column |
| `In Progress` | Second column |
| `In Review` | Third column |
| `Done` | Fourth column |

Matching is case-insensitive.

### `board skills list`

Lists agent guides embedded in the `board` binary.

### `board skills get <name>`

Prints one guide. Names come from `board skills list`. Use `reference` for this document.

### `board sync`

Operates on `.agent-board/` in the current directory. It does not forward to a running desktop process. Sync workflow: [How to review a remote push](sync.md). Connectors: [Jira](connectors/jira.md), [GitHub](connectors/github.md).

| Command | Effect |
| --- | --- |
| `sync init file <path>` | Writes `remote.json` for a JSON file snapshot (local testing). Jira and GitHub: **Push…** in Agent Board |
| `sync status` | Prints the push plan. Create rows are marked `IRREVERSIBLE`. Does not send it |

`sync fetch`, `sync pull`, and `sync push` exit with an error. Fetch, pull, and push run from **Push…** in the Agent Board window.

### `board version`

Prints the module version and VCS revision when the binary was built with version metadata.

## Forwarding to a running app

Agent Board registers a single-instance lock under the name `AgentBoard`. When the desktop app is already running, a later `board` (or `agent-board`) process forwards its arguments to the first process and exits. The first process runs the command against its in-memory store and refreshes the board view.

When no instance is running, `board` runs the command in a short-lived process with a fresh in-memory store. The command output is still valid, but nothing is saved after exit and no window opens.

To change the board the user sees, start Agent Board before you run `board move`.

## Exit codes

| Code | Meaning |
| --- | --- |
| 0 | Success, or args forwarded to a running instance |
| 1 | Usage error, unknown status, or missing work item |

Errors print on stderr.

## Agents

The repository skill at `.agents/skills/board-skills/SKILL.md` tells agents to load guides from the CLI:

```sh
board skills get core
board skills get reference
```

The guide in `board skills get core` is the operational how-to. This file is the dry reference.