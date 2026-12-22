---
name: mygo-skills
description: Use for any work on this MyGo app (github.com/egoist/mygo) — UI, windows, Go code, upgrades, native modules, or driving the running app. Read the matching local skill under .agents/skills/.
---

# MyGo skills (local)

Agent Board pins MyGo in `go.mod`. **Read the local files below** for agent guidance.

Run `just install` from the repository root so `agent-board` is on `PATH`.

| When | Skill |
| --- | --- |
| Change or fix native UI, crashes, MyGo upgrades | [mygo-maintenance](../mygo-maintenance/SKILL.md) |
| Swift, Kotlin, Rust, or Zig native modules | [mygo-native-modules](../mygo-native-modules/SKILL.md) |
| Drive the desktop window | `agent-browser skills get electron` and [Agent Board desktop UI](../agent-board/references/desktop-ui.md) |

Open **one** skill for the task at hand.

After bumping `github.com/egoist/mygo`, refresh the copies from upstream: `just sync-skills`.