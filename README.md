# Agent Board

A Jira-style Kanban board built with [MyGo](https://github.com/egoist/mygo)'s native Go UI. Drag a work item card to another column to change its status.

## Run

Requires Go 1.27.3 or newer.

```sh
go run ./cmd/agent-board
```

### Board CLI

The same `agent-board` binary handles shell commands. See [docs/cli.md](docs/cli.md) for the command reference, [docs/sync.md](docs/sync.md) for reviewing a remote push, and [docs/connectors/](docs/connectors/README.md) for Jira and GitHub.

```sh
go run ./cmd/agent-board list
go run ./cmd/agent-board move SCRUM-8 "In Review"
go run ./cmd/agent-board skills get core
```

When Agent Board is already running, the command is forwarded to its process and
the board updates in place. Statuses are `To Do`, `In Progress`, `In Review`,
and `Done` (hyphens are accepted in place of spaces). The current board uses an
in-memory store, so CLI changes last only for the lifetime of the running app.

## Project structure

- `cmd/agent-board` is the process entry point.
- `internal/app` wires the application lifecycle, board store, and desktop window.
- `internal/board` defines board data and operations behind a store interface.
- `internal/desktop` renders the board and calls the board store for user actions.

The app requests MyGo's single-instance lock before creating a window. Later launches forward their arguments to the running process through `OnSecondInstance` and activate its window. CLI parsing lives in `internal/command` and uses the same board store operations as the UI.
