# Agent Board

## Tools

- Always use the local `mygo-skills` router (`.agents/skills/mygo-skills/`) for MyGo work; read the linked `mygo-*` skills there.
- Use **agent-browser** when driving the desktop UI: `agent-browser skills get core`, then `agent-browser skills get electron`. Agent Board specifics: `.agents/skills/agent-board/references/desktop-ui.md`.
- Use `agent-board` when listing or moving Kanban cards from the shell (`.agents/skills/agent-board/SKILL.md`, or `agent-board skills get core`).

Start from the repository root with `just install` so `agent-board` is on `PATH`.