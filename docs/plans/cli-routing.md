# Route board commands by the caller's directory

Agents already run `board list` and `board move` from the repo they are editing.
Those commands must select the project for that repo, persist the change, and leave other projects alone.

## Current gap

`internal/app.RunCLI` builds `board.NewMemoryStore()` when no window is running.
The command prints a valid table, then the process exits and the change is gone.
`docs/cli.md` documents that behavior.

When the window is running, `cmd/board` takes the MyGo single-instance lock, fails, and forwards args.
`internal/app.Run` handles `OnSecondInstance` with `func(args []string, _ string)`.
MyGo passes the caller's working directory as that second argument.
The handler ignores it and always talks to the one in-memory store.

`board sync` skips forwarding on purpose, because sync reads `.agent-board/` in the caller's directory.
After [Store data in XDG directories](storage.md), sync can use the same project lookup as `list` and `move`.

## Selection

Every `board` command except `skills` and `version` resolves a project:

1. Take the working directory of the `board` process.
   When the desktop process handles a forwarded command, take the working directory MyGo passed with the args.
2. `project.ResolveRoot` on that directory.
3. `project.Open` on that root.
4. Run the command against that project's store.

`board list` in `/home/econn/git/nsmbu-recomp` prints that repo's cards.
The same command in `/home/econn/git/agent-board` prints the other board.

Add `--project <id>` for the rare case where the caller is outside the repo.
Add `board projects` to print id, name, and root, one project per line.

## Persistence without a window

Headless `board` opens the disk store and writes `board.json` before it exits.
Agents can update a board while Agent Board is closed.
The next window open shows those cards.

## Window and CLI together

Keep one desktop process and the `AgentBoard` lock.
A forwarded `board move` writes the project for the caller's directory.
If that project is the one on screen, refresh the Kanban.
If the window is showing a different project, leave the view where it is.
The other project's file still updates, and the project list can show a new card count on next paint.

`OnSecondInstance` must pass the working directory into project lookup.
Drop the current pattern of running CLI commands against whatever store the window opened with.

## Skills and docs

Update `cmd/board/skills/core/SKILL.md`, `docs/cli.md`, and `README.md` in the same change that lands routing.
After editing `docs/cli.md`, run `just sync-cli-doc`.

The core skill should say:

- Run `board` from the repo you are changing.
- Changes persist under the XDG data directory.
- The window does not need to be open.

## Done when

- With no window running, `board move` in `nsmbu-recomp` survives process exit and shows up on the next `board list` in that repo.
- `board list` in `agent-board` shows only that repo's cards.
- With the window open on `agent-board`, `board move` from `nsmbu-recomp` changes the `nsmbu-recomp` file and leaves the visible board alone.
- `just check` still lists and moves, using a disk store and a temp `XDG_DATA_HOME`.
