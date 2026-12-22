# Agent Board

A Jira-style Kanban board for a git repo, built with [MyGo](https://github.com/egoist/mygo)'s native Go UI.
Drag a work item card to another column to change its status.

![Kanban board with a project sidebar and To Do, In Progress, In Review, and Done columns](docs/screenshots/board.png)

## Screenshots

Click a card to open the work item.

![Work item dialog for AGENT-4 Make a local board you can actually use](docs/screenshots/ticket.png)

**Push…** opens a dialog to connect GitHub or Jira and review the plan before anything is sent.

![Review push dialog with GitHub selected and a repository field](docs/screenshots/push.png)

## Run

From the repository root:

```sh
just install
just run
```

`just install` puts `agent-board` on `PATH` (`GOBIN` or `GOPATH/bin`).
Live-reload the desktop app with `just dev`.

### Board CLI

The same `agent-board` binary handles shell commands.
See [docs/cli.md](docs/cli.md) for the command reference, [docs/sync.md](docs/sync.md) for reviewing a remote push, and [docs/connectors/](docs/connectors/README.md) for Jira and GitHub.

```sh
agent-board tickets init
agent-board create "Store data in XDG directories"
agent-board list
agent-board move AGENT-1 "In Review"
agent-board skills get core
```

When Agent Board is already running, the command is forwarded to its process and the board updates in place.
Statuses are `To Do`, `In Progress`, `In Review`, and `Done` (hyphens are accepted in place of spaces).
After `agent-board tickets init`, local cards live as frontmatter markdown in `.agent-board/tickets/` and project settings in `.agent-board/project.json`, tracked in git with the repo.

## Project structure

- `cmd/agent-board` is the process entry point.
- `internal/app` wires the application lifecycle, board store, and desktop window.
- `internal/board` defines board data and operations behind a store interface.
- `internal/desktop` renders the board and calls the board store for user actions.

The app requests MyGo's single-instance lock before creating a window.
Later launches forward their arguments to the running process through `OnSecondInstance` and activate its window.
CLI parsing lives in `internal/command` and uses the same board store operations as the UI.

## Design reference

Toolbar, sidebar, and column icons are adapted from [OpenBoard](https://github.com/igorsyrbu/openboard) (MIT): the 16×16 line icons in [`linux/src/ui.rs`](https://github.com/igorsyrbu/openboard/blob/main/linux/src/ui.rs) and Phosphor fill paths in [`linux/src/icons.rs`](https://github.com/igorsyrbu/openboard/blob/main/linux/src/icons.rs).

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md).

## License

[MIT](LICENSE)
