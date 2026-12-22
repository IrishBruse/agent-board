---
name: board-skills
description: Shell CLI for the Agent Board Kanban (list and move cards). Use when an agent needs board state or column changes without driving the native UI.
---

# board skills

Discovery stub, not the full guide. Load workflow content from the `board` CLI the repo builds:

```sh
go run ./cmd/board skills get core        # loop, forwarding, errors
go run ./cmd/board skills get reference   # command reference (docs/cli.md)
```

After `go install ./cmd/board`, drop the `go run ./cmd/board` prefix.

Human-readable reference also lives in `docs/cli.md` at the repository root.