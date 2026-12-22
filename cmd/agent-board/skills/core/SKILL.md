---
name: agent-board
description: List and move work items on the Agent Board Kanban from the shell. Use when an agent needs board state or to change a card column without driving the native UI.
---

# agent-board

CLI for the Agent Board Kanban.
Status columns match the desktop app.

## When to use

Typical requests: list cards, create a ticket, read a key, move AGENT-3 to In Review, sync agent work with the board the user sees.

Prefer `agent-board` over dragging in the UI and over editing `.agent-board/tickets/*.md` by hand.

## Start here

From the repository root, put the CLI on `PATH`:

```bash
just install
```

Load the command reference before you run anything:

```bash
agent-board skills get core      # this guide
agent-board skills get reference # full command reference (docs/cli.md)
```

## The usual loop

1. `agent-board tickets init` once per repo that should keep cards in git.
2. `agent-board list` - tab-separated KEY, STATUS, TITLE.
3. `agent-board create`, `show`, `edit`, `delete`, `archive`, `unarchive`, or `move` as needed.
   Status is `To Do`, `In Progress`, `In Review`, or `Done` (hyphens instead of spaces are fine).
4. `agent-board list` again when you want to verify.

If a ticket operation is missing, extend the CLI and the app, then run the new command.

When Agent Board is already open, the desktop window refreshes after CLI changes (forwarded commands, or a disk reload while `just dev` is running).

## Running app vs headless

| Situation | What happens |
| --- | --- |
| Agent Board window running | `agent-board` forwards to a packaged app, or writes the store while `just dev` is open; the live board updates. |
| Nothing running | `agent-board` opens the project for the current directory and writes `.agent-board/tickets/*.md` or the XDG `board.json`. |

For changes the user should see in an open window, start Agent Board first (`just dev`, `just run`, or `agent-board` with no subcommands), then use the CLI.

## Remote sync

`agent-board sync status` prints the plan from the current project's XDG sync directory.
It does not send changes.

Fetch, pull, and push run only from **Push** in the Agent Board window.
Jira and GitHub setup is there too (**Connect**), not `agent-board sync init`.
The user checks **I reviewed this plan** before **Push** enables.
Do not try `agent-board sync push`.
Jira uses `acli`; GitHub uses `gh` - not stored API tokens.

How-to: `docs/sync.md`.
Connectors: `docs/connectors/jira.md`, `docs/connectors/github.md`.
Command list: `agent-board skills get reference`.

## Errors you will see

- `unknown command` - `list`, `show`, `create`, `edit`, `delete`, `archive`, `unarchive`, `move`, `tickets`, and `sync` exist today.
- `unknown status` - use one of the four column names.
- `work item not found` - check KEY with `agent-board list`.
- `runs only in the Agent Board window` - fetch, pull, and push are not CLI commands.

## Desktop UI automation

To read and drive the native window (snapshots, clicks, screenshots), use **agent-browser**: `agent-browser skills get core`, then `agent-browser skills get electron`.
Agent Board setup: `.agents/skills/agent-board/references/desktop-ui.md`.
Prefer `agent-board list`/`move` when you only need card state.
