---
name: agent-board
description: List and move work items on the Agent Board Kanban from the shell. Use when an agent needs board state or to change a card column without driving the native UI.
---

# agent-board

CLI for the Agent Board Kanban. Status columns match the desktop app.

## When to use

Typical requests: list cards, read a key's status, move SCRUM-8 to In Review, sync agent work with the board the user sees.

Prefer `agent-board` over dragging in the UI when you already know the key and target column.

## Start here

Load the command reference before you run anything:

```bash
go run ./cmd/agent-board skills get core      # this guide
go run ./cmd/agent-board skills get reference # full command reference (docs/cli.md)
```

Install once in your PATH:

```bash
go install ./cmd/agent-board
agent-board skills get reference
```

## The usual loop

1. `agent-board list` — tab-separated KEY, STATUS, TITLE.
2. Pick the row you need, or confirm the key the user gave you.
3. `agent-board move <key> <status>` — status is `To Do`, `In Progress`, `In Review`, or `Done` (hyphens instead of spaces are fine).
4. `agent-board list` again when you want to verify.

When Agent Board is already open, the desktop window refreshes after a forwarded command.

## Running app vs headless

| Situation | What happens |
| --- | --- |
| Agent Board window running | `agent-board` forwards to it; the live board updates. |
| Nothing running | `agent-board` uses a one-off in-memory copy; output is correct but nothing persists and the UI does not open. |

For changes the user should see, start Agent Board first (`go run ./cmd/agent-board` or `just dev`), then use `agent-board list` and `agent-board move`.

## Remote sync

`agent-board sync status` prints the plan in `.agent-board/`. It does not send changes.

Fetch, pull, and push run only from **Push…** in the Agent Board window. Jira and GitHub setup is there too (**Connect**), not `agent-board sync init`. The user checks **I reviewed this plan** before **Push** enables. Do not try `agent-board sync push`. Jira uses `acli`; GitHub uses `gh` — not stored API tokens.

How-to: `docs/sync.md`. Connectors: `docs/connectors/jira.md`, `docs/connectors/github.md`. Command list: `agent-board skills get reference`.

## Errors you will see

- `unknown command` — `list`, `move`, and `sync` exist today.
- `unknown status` — use one of the four column names.
- `work item not found` — check KEY with `agent-board list`.
- `runs only in the Agent Board window` — fetch, pull, and push are not CLI commands.

## MyGo UI automation

To click and drag in the native window, use MyGo's automation CLI (`go tool mygo skills get automation`), not `agent-board`.