# Agent Board CLI reference

<!-- Embedded at cmd/agent-board/referencedoc/cli.md — run `just sync-cli-doc` after edits. -->

The `agent-board` command lists work items and moves them between Kanban columns. It uses the same status names as the Agent Board desktop app. With no subcommands, it opens the desktop window.

## Run the CLI

From this repository:

```sh
just install
agent-board list
agent-board move SCRUM-8 "In Review"
```

`just install` puts `agent-board` on `PATH`. Live-reload the desktop app with `just dev`.

## Commands

### `agent-board list`

Prints every work item as a tab-separated table:

```text
KEY     STATUS       TITLE
SCRUM-8 In Progress  Add MCP
```

No flags. Exit code 0 on success.

### `agent-board move <key> <status>`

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

### `agent-board skills list`

Lists agent guides embedded in the `agent-board` binary.

### `agent-board skills get <name>`

Prints one guide. Names come from `agent-board skills list`. Use `reference` for this document.

### `agent-board skills install [dir]`

In the agent-board repository, symlinks `.agents/skills/agent-board` to `cmd/agent-board/skills/core` so harnesses read the same guide as `skills get core`. Optional `dir` is the repo root (default: current directory).

### `agent-board sync`

Operates on `.agent-board/` in the current directory. It does not forward to a running desktop process. Sync workflow: [How to review a remote push](sync.md). Connectors: [Jira](connectors/jira.md), [GitHub](connectors/github.md).

| Command | Effect |
| --- | --- |
| `sync init file <path>` | Writes `remote.json` for a JSON file snapshot (local testing). Jira and GitHub: **Push…** in Agent Board |
| `sync status` | Prints the push plan. Create rows are marked `IRREVERSIBLE`. Does not send it |

`sync fetch`, `sync pull`, and `sync push` exit with an error. Fetch, pull, and push run from **Push…** in the Agent Board window.

### `agent-board version`

Prints the module version and VCS revision when the binary was built with version metadata.

## Forwarding to a running app

Agent Board registers a single-instance lock under the name `AgentBoard`. When the desktop app is already running, a later `agent-board list` or `agent-board move` process forwards its arguments to the first process and exits. The first process runs the command against its in-memory store and refreshes the board view.

When no instance is running, `agent-board` runs the command in a short-lived process with a fresh in-memory store. The command output is still valid, but nothing is saved after exit and no window opens.

To change the board the user sees, start Agent Board before you run `agent-board move` (for example `just dev`, `just run`, or `agent-board` with no subcommands).

## Exit codes

| Code | Meaning |
| --- | --- |
| 0 | Success, or args forwarded to a running instance |
| 1 | Usage error, unknown status, or missing work item |

Errors print on stderr.

## Agents

In this repository, `.agents/skills/agent-board` is a symlink to `cmd/agent-board/skills/core` (create or refresh with `agent-board skills install`). Agents read that file; it matches `agent-board skills get core`.

```sh
agent-board skills get core       # same guide as .agents/skills/agent-board/SKILL.md
agent-board skills get reference  # this document (embedded from docs/cli.md)
```

`agent-board skills install` links `.agents/skills/agent-board` to the embedded skill directory when run inside the agent-board repo.