# Keep remote sync inside the project directory

Jira and GitHub sync already work from **Push…** in the window.
Fetch, pull, and the reviewed push stay on that path.
The change in this plan is where the files live, and which project they belong to.

## Current layout

`syncboard.Open(".agent-board")` creates a folder in the process working directory.
`docs/sync.md` tells you to start Agent Board from the directory where you want `.agent-board/`.
The live GitHub test writes `/home/econn/git/nsmbu-recomp/.agent-board`.
`.gitignore` ignores `.agent-board/`.

That ties a remote to whichever directory the window happened to start in.
It also puts Agent Board files inside the repo the agent is editing.

## Target layout

Each project directory under XDG data holds the sync files:

```text
~/.local/share/agent-board/projects/nsmbu-recomp-<id>/
  project.json
  board.json
  remote.json
  working.json
  upstream.json
```

`internal/app.openBoard` opens the project for the window's selected project, then `syncboard.Open` on that project directory.
`board sync status` and `board sync init file` resolve the project from the caller's directory, same as `board list`.

When `remote.json` exists, the Kanban reads `working.json`, which is what `desktop.syncedStore` already does.
When `remote.json` is absent, the Kanban reads `board.json`.

Connecting a remote copies the current local cards into `working.json` only if `working.json` is empty.
Pull from the remote remains an explicit **Pull** or **Pull into board**.

## Push review stays in the window

Keep the current safety rules:

- Fetch writes `upstream.json` and leaves the board unchanged.
- Pull refuses to drop unpushed local edits.
- **Push** stays disabled until **I reviewed this plan** is checked.
- Creates stay marked `IRREVERSIBLE`.
- `board sync push` still exits with an error.
- Jira still goes through `acli`.
  GitHub still goes through `gh`.

## Import an old workspace

On project open, if the repo root still has `.agent-board/` and the XDG project directory has no `remote.json`, copy `remote.json`, `working.json`, and `upstream.json` into the project directory.
Leave the old folder in place for one release so a failed copy is recoverable.
Stop creating `.agent-board/` in the repo.

Update `TestFetchAndPullNSMBUIssues` to use a temp project directory.
Keep `LOCALBOARD_LIVE_ROOT` working as an override, or rename it to `AGENT_BOARD_LIVE_ROOT` in the same change and accept the old name.

## Docs

Rewrite the start of `docs/sync.md`: connect a remote on the open project, with files in the XDG project directory.
Update `docs/cli.md` so `board sync` describes the project resolved from the caller's directory.

## Done when

- Connecting GitHub on the `nsmbu-recomp` project writes `remote.json` under that project's XDG directory.
- The `nsmbu-recomp` repo gains no new `.agent-board/` folder.
- `board sync status` from that repo prints the plan for that project.
- An existing `.agent-board/` in the repo is copied once into the project directory.
- Fetch, pull, and reviewed push still behave as `docs/sync.md` describes today.
