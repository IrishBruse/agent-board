# Plans

Agent Board is a Kanban window and a `board` CLI.
Today it shows one in-memory sample board, and `board` changes last only while that window stays open.
These plans turn it into a small Jira-style tracker: one project per git repo, boards you open from a project list, and data stored in the XDG directories under the user home.

Read the plans in this order.
Each later plan depends on the ones above it.

1. [Store data in XDG directories](storage.md)
2. [Give each repo its own project](projects.md)
3. [Route `board` commands by the caller's directory](cli-routing.md)
4. [Make a local board you can actually use](local-board.md)
5. [Open boards from a project list](project-list.md)
6. [Keep remote sync inside the project directory](sync-workspace.md)

## What exists today

- `internal/board.MemoryStore` holds sample `SCRUM-*` cards in process memory.
- `internal/app.openBoard` opens `.agent-board/` relative to the desktop process working directory.
- `board list` and `board move` use a fresh memory store when no window is running.
- When the window is running, MyGo forwards CLI args to that one process.
  The second `OnSecondInstance` argument is ignored, so the caller's directory never reaches the store.
- **Add work item**, **New task**, **Search**, and **Filter** are drawn and do nothing.
- Ticket view can show a remote issue body.
  Local cards show a placeholder.

## Target behavior

Start Agent Board.
The window shows a project list.
Open `nsmbu-recomp`.
The Kanban for that repo appears.

From `/home/econn/git/nsmbu-recomp`, an agent runs `board list` and `board move`.
Those commands read and write the `nsmbu-recomp` board, even when the window is closed, and even when the window is showing a different project.

A second repo, such as `/home/econn/git/agent-board`, has its own project and its own cards.

Board files live under `$XDG_DATA_HOME/agent-board`, which defaults to `~/.local/share/agent-board`.
Config, cache, session state, and runtime files use the matching XDG bases.
The repo working tree stays free of board data.

## Out of scope for this set

Comments, assignees, custom workflows, attachments, and a hosted server stay later work.
Jira and GitHub sync stay in the product.
They move onto the per-project store in [Keep remote sync inside the project directory](sync-workspace.md).

## Board tickets (this repo)

Each plan above is tracked on the **agent-board** project board as `AGENT-1` … `AGENT-6` (label `plan`, body links back to the matching file here).
Open Agent Board from this repository (`just run` or `agent-board` with no args) and select **agent-board** in the sidebar.

Headless `agent-board list` still reads the in-memory sample board until [Route `board` commands by the caller's directory](cli-routing.md) lands (`AGENT-3`).
