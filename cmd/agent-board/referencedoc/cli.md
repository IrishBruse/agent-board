# Agent Board CLI reference

<!-- Embedded at cmd/agent-board/referencedoc/cli.md — run `just sync-cli-doc` after edits. -->

The `agent-board` command lists work items, creates, edits, deletes, and archives them, and moves them between Kanban columns.
It uses the same status names as the Agent Board desktop app.
With no subcommands, it opens the desktop window.

## Run the CLI

From this repository:

```sh
just install
agent-board tickets init
agent-board create --label plan "Store data in XDG directories"
agent-board list
agent-board move AGENT-1 "In Review"
```

`just install` puts `agent-board` on `PATH`.
Live-reload the desktop app with `just dev`.

## Commands

### `agent-board list`

Prints every work item as a tab-separated table:

```text
KEY     STATUS       TITLE
SCRUM-8 In Progress  Add MCP
```

No flags.
Exit code 0 on success.

### `agent-board tickets init`

Creates `.agent-board/tickets/` in the current git repo and `.agent-board/project.json` for project settings.
After that, local cards are frontmatter markdown files named `<KEY>.md`.
The CLI writes those files on `create`, `edit`, `move`, `delete`, `archive`, and `unarchive`.

### `agent-board show <key>`

Prints key, status, title, labels, and the markdown body.

### `agent-board create [--status <status>] [--body <text>] [--label <name>] <title>`

Creates a card.
Status defaults to `To Do`.
Repeat `--label` for more than one label.
`--body -` reads the body from stdin.
Prints `Created <KEY>`.

### `agent-board edit`

```text
agent-board edit <key> [--title <text>] [--status <status>] [--body <text>] [--label <name>]
```

Updates fields on an existing card.
Repeat `--label` to replace the label list.

### `agent-board delete <key>`

Removes a card from the board and deletes its markdown file when tickets use `.agent-board/tickets/`.
Prints `Deleted <KEY>`.

### `agent-board archive <key>`

Hides a card from the board and from `list`.
When tickets use `.agent-board/tickets/`, the markdown file moves to `.agent-board/tickets/archive/`.
`show` still prints the card, including `ARCHIVED	true`.
Prints `Archived <KEY>`.

### `agent-board unarchive <key>`

Restores an archived card to the board and to `list`.
When tickets use `.agent-board/tickets/`, the markdown file moves back to `.agent-board/tickets/`.
Prints `Unarchived <KEY>`.

### `agent-board move <key> <status>`

Changes the column for `key`.
Prints one line:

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

Prints one guide.
Names come from `agent-board skills list`.
Use `reference` for this document.

### `agent-board skills install [dir]`

In the agent-board repository, symlinks `.agents/skills/agent-board` to `cmd/agent-board/skills/core` so harnesses read the same guide as `skills get core`.
Optional `dir` is the repo root (default: current directory).

### `agent-board sync`

Resolves the git project from the current directory and uses that project's sync directory under XDG data.
It does not forward to a running desktop process.
Sync workflow: [How to review a remote push](sync.md).
Connectors: [Jira](connectors/jira.md), [GitHub](connectors/github.md).

| Command | Effect |
| --- | --- |
| `sync init file <path>` | Writes `remote.json` for a JSON file snapshot (local testing). Jira and GitHub: **Push** in Agent Board |
| `sync status` | Prints the push plan. Create rows are marked `IRREVERSIBLE`. Does not send it |

`sync fetch`, `sync pull`, and `sync push` exit with an error.
Fetch, pull, and push run from **Push** in the Agent Board window.

### `agent-board version`

Prints the module version and VCS revision when the binary was built with version metadata.

## Forwarding to a running app

Agent Board registers a single-instance lock under the name `AgentBoard`.
When a packaged desktop app is already running, a later `agent-board list` or `agent-board move` process forwards its arguments to the first process and exits.
The first process runs the command and refreshes the board view.

`just dev` uses a separate development instance lock, so the CLI writes the store on disk.
The open window reloads that store about every 400 ms, including after `create`, `edit`, `delete`, `archive`, `unarchive`, and `move`.

When no instance is running, `agent-board` opens the project for the current directory and writes the local store (`.agent-board/tickets/*.md` after `tickets init`, otherwise `board.json` under the XDG project directory).

When the window is running, start a matching build so forwarded `create`, `edit`, `archive`, and `show` exist in that process.

## Exit codes

| Code | Meaning |
| --- | --- |
| 0 | Success, or args forwarded to a running instance |
| 1 | Usage error, unknown status, or missing work item |

Errors print on stderr.

## Agents

In this repository, `.agents/skills/agent-board` is a symlink to `cmd/agent-board/skills/core` (create or refresh with `agent-board skills install`).
Agents read that file; it matches `agent-board skills get core`.

```sh
agent-board skills get core       # same guide as .agents/skills/agent-board/SKILL.md
agent-board skills get reference  # this document (embedded from docs/cli.md)
```

`agent-board skills install` links `.agents/skills/agent-board` to the embedded skill directory when run inside the agent-board repo.
