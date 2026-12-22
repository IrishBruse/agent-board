# Open boards from a project list

The window is how you look at boards.
It needs a place that lists projects and opens one.
That place is the first screen of Agent Board, and a **Projects** control on the board header that returns to it.

## Launch

`just run` (or `agent-board` with no subcommands) opens the project list.
The list reads `projects.json` from the XDG data directory.

Each row shows:

- Project name
- Canonical root path
- Card counts for the four statuses, or a single total if counts are expensive to keep fresh

Click a row to open that project's Kanban.
The header title becomes the project name.
**Projects** returns to the list.

If `projects.json` is empty, the list says so and offers **Add project**.

## Add project

**Add project** asks for a directory.
Resolve that directory with the same root rules as [Give each repo its own project](projects.md).
Create the project if needed, then open its board.

A project also appears when `board` first runs in a repo.
The next time the list opens, that row is there.

## Last project

Write the last opened project id to `$XDG_STATE_HOME/agent-board/session.json`.
On the next launch, open the project list.
Restoring straight into the last board can wait until the list itself is reliable.
State is the right home for that id either way.

## Starting directory

If Agent Board starts with a working directory inside a known or new repo, still show the project list first.
Opening boards from the list is the path into a Kanban.

CLI commands keep using cwd.
The window and the CLI share files.
Each CLI command still picks its project from cwd.

## Layout

Keep the current Kanban in `internal/desktop/view.go`.
Add `internal/desktop/projects.go` for the list.
`internal/app.Run` owns which view is mounted: list or board.

Follow the existing MyGo rules: build elements in the view function, run disk I/O off the UI thread, and apply results with `ui.Current().Post`.

## Done when

- Launching Agent Board shows every project in `projects.json`.
- Opening `nsmbu-recomp` shows that board.
- **Projects** returns to the list, and opening `agent-board` shows a different board.
- **Add project** on `/home/econn/git/nsmbu-recomp` creates or opens that project.
- After `board create` in a repo the window has never opened, the new project appears on the list.
