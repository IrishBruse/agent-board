---
name: agent-board
description: Shell CLI for the Agent Board Kanban (list and move cards). Use when an agent needs board state or column changes without driving the native UI.
---

# agent-board skills

Discovery stub, not the full guide. Load workflow content from the `agent-board` CLI the repo builds:

```sh
go run ./cmd/agent-board skills get core        # loop, forwarding, errors
go run ./cmd/agent-board skills get reference   # command reference (docs/cli.md)
```

After `go install ./cmd/agent-board`, drop the `go run ./cmd/agent-board` prefix.

Human-readable reference also lives in `docs/cli.md` at the repository root.