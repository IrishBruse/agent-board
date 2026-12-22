# Contributing

Agent Board is a MyGo desktop app.
Run commands from the repository root.

## Develop

```sh
just install
just run
```

Live-reload the window with `just dev`.

## Check a change

```sh
just vet
just test
```

After you edit `docs/cli.md`, run `just sync-cli-doc` so the embedded CLI reference stays in sync.

## Screenshots

`README.md` uses PNGs under `docs/screenshots/`. Regenerate them on a machine with a graphical session:

```sh
npm i -g agent-browser && agent-browser install
just update-screenshots
```

The script builds Agent Board with the `e2e` tag (automation plugin), launches it with `MYGO_AUTOMATION`, and drives the window with `mygo-automation` (see [desktop UI automation](.agents/skills/agent-board/references/desktop-ui.md)). Close any other Agent Board window first (single-instance lock). Optional env: `AGENT_BOARD_SCREENSHOT_ROOT` (app working directory), `AGENT_BOARD_SCREENSHOT_TICKET` (default `AGENT-4`), `AGENT_BOARD_SCREENSHOT_TITLE`.

## Docs

- [CLI reference](docs/cli.md)
- [Review a remote push](docs/sync.md)
- [Jira and GitHub connectors](docs/connectors/README.md)