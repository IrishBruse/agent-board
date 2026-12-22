# Agent Board desktop UI (agent-browser)

Drive the native window with [agent-browser](https://agent-browser.dev/) over Chrome DevTools, not `agent-board list`/`move`.

## Install

```sh
just install
npm i -g agent-browser && agent-browser install
```

Load workflow docs from the CLI (they match the installed version):

```sh
agent-browser skills get core
agent-browser skills get electron
```

## Start Agent Board with CDP

Quit any running Agent Board window (single-instance lock), then launch with a remote debugging port:

```sh
agent-board --remote-debugging-port=9333
```

For live reload during UI work, use the same flag with `just dev` if your shell forwards app args, or run a built binary from `just build-screenshot`.

## Connect and drive

```sh
agent-browser connect 9333
agent-browser snapshot -i
agent-browser click @e2
agent-browser wait --text "Add MCP"
agent-browser screenshot /tmp/board.png
```

Re-snapshot after every click that opens a dialog or changes the tree; `@eN` refs go stale when the UI updates.

## When to use the CLI instead

Prefer `agent-board list` and `agent-board move` when you already know the card key and target column and only need board state, not pixels or dialogs.