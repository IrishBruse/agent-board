# Agent Board desktop UI (mygo-automation)

Drive the native MyGo window with [mygo-automation](https://github.com/egoist/mygo/tree/main/plugins/automation/cmd/mygo-automation), not `agent-board list`/`move`.

## Install

```sh
just install
go install github.com/egoist/mygo/plugins/automation/cmd/mygo-automation
```

```sh
mygo-automation skills
```

## Start Agent Board with automation

Quit any running Agent Board window (single-instance lock), then launch an **e2e** build with a socket path:

```sh
just build-screenshot /tmp/agent-board-e2e
SOCK="${XDG_RUNTIME_DIR:-/tmp}/agent-board.sock"
rm -f "$SOCK"
MYGO_AUTOMATION="$SOCK" /tmp/agent-board-e2e
```

Use the repository root as the working directory when capturing README screenshots (`just update-screenshots` does this for you).

## Connect and drive

```sh
mygo-automation open --socket "$SOCK"
mygo-automation snapshot -i
mygo-automation press key=AGENT-4 --settle
mygo-automation wait --text "Make a local board you can actually use"
mygo-automation screenshot /tmp/ticket.png
```

Re-snapshot after every press that opens a dialog or changes the tree; `@eN` refs go stale when the UI updates.

## When to use the CLI instead

Prefer `agent-board list` and `agent-board move` when you already know the card key and target column and only need board state, not pixels or dialogs.