# Contributing

Agent Board is a MyGo desktop app.
Run commands from the repository root.

## Develop

Requires Go 1.27.3 or newer.

```sh
go run ./cmd/agent-board
```

Live-reload the window with `go tool mygo dev` or `just dev`.

## Check a change

```sh
go tool mygo vet .
CGO_ENABLED=0 go test ./...
```

After you edit `docs/cli.md`, run `just sync-cli-doc` so the embedded CLI reference stays in sync.

## Docs

- [CLI reference](docs/cli.md)
- [Review a remote push](docs/sync.md)
- [Jira and GitHub connectors](docs/connectors/README.md)
