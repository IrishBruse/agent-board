# Localboard

A Jira-style Kanban board built with [MyGo](https://github.com/egoist/mygo)'s native Go UI. Drag a work item card to another column to change its status.

## Run

Requires Go 1.27.3 or newer.

```sh
go run ./cmd/localboard
```

Launch the same app command with board arguments to list items or move one:

```sh
go run ./cmd/localboard list
go run ./cmd/localboard move SCRUM-8 "In Review"
```

When Localboard is already running, the command is forwarded to its process and
the board updates in place. Statuses are `To Do`, `In Progress`, `In Review`,
and `Done` (hyphens are accepted in place of spaces). The current board uses an
in-memory store, so CLI changes last only for the lifetime of the running app.

## Project structure

- `cmd/localboard` is the process entry point.
- `internal/app` wires the application lifecycle, board store, and desktop window.
- `internal/board` defines board data and operations behind a store interface.
- `internal/desktop` renders the board and calls the board store for user actions.

The app requests MyGo's single-instance lock before creating a window. Later launches forward their arguments to the running process through `OnSecondInstance` and activate its window. CLI parsing lives in `internal/command` and uses the same board store operations as the UI.
