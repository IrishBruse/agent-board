# Store data in XDG directories

Agent Board needs a durable home for projects, boards, and session state.
That home follows the [XDG Base Directory Specification](https://specifications.freedesktop.org/basedir-spec/latest/).
User files stay under the bases below.
The application creates a missing directory with mode `0700`.

Grok keeps project files in `~/.grok`.
That layout puts mixed data, config, cache, and runtime files in one home-directory folder.
Agent Board splits those kinds of files across the XDG bases so backup, cleanup, and multi-machine home directories behave the way Linux tools expect.

## Bases and defaults

Honor each variable when it is set to an absolute path.
Ignore a relative value and use the default.

| Kind | Variable | Default on this machine | Agent Board path |
| --- | --- | --- | --- |
| Data | `$XDG_DATA_HOME` | `/home/econn/.local/share` | `$XDG_DATA_HOME/agent-board` |
| Config | `$XDG_CONFIG_HOME` | `/home/econn/.config` | `$XDG_CONFIG_HOME/agent-board` |
| State | `$XDG_STATE_HOME` | `/home/econn/.local/state` | `$XDG_STATE_HOME/agent-board` |
| Cache | `$XDG_CACHE_HOME` | `/home/econn/.cache` | `$XDG_CACHE_HOME/agent-board` |
| Runtime | `$XDG_RUNTIME_DIR` | `/run/user/1000` | `$XDG_RUNTIME_DIR/agent-board` |

On this account the XDG variables other than `XDG_RUNTIME_DIR` are unset, so the defaults apply.

## What goes where

**Data** holds anything the user would miss after a reinstall of the binary: the project index, each project's board, and remote sync snapshots.

```text
~/.local/share/agent-board/
  projects.json
  projects/
    nsmbu-recomp-<id>/
      project.json
      board.json
      remote.json
      working.json
      upstream.json
```

`projects.json` lists known projects.
Each `projects/<id>/` directory is one repo.
`board.json` is the local Kanban when the project has no remote.
`remote.json`, `working.json`, and `upstream.json` are the current `syncboard.Dir` files, moved out of the repo.
See [Give each repo its own project](projects.md) for the id and [Keep remote sync inside the project directory](sync-workspace.md) for the sync files.

**Config** holds user preferences that are safe to copy between machines, such as default columns if that lands later.
The first version can create the directory and leave it empty.

**State** holds restartable UI state: last opened project id, and later window size.
Losing state is acceptable.
Losing `board.json` is not.

**Cache** holds rebuildable files, such as fetched ticket bodies.
The first version can skip cache and read tickets from the remote on each open, which is what `ViewTicket` already does.

**Runtime** holds sockets and lock files for the current login session.
MyGo already owns the `AgentBoard` single-instance lock.
If Agent Board adds its own runtime files, they go here.
Runtime files last only for the current login session.

## Code

Add a small package, `internal/xdg`, that returns the five Agent Board directories.
`internal/app`, `internal/command`, and `internal/syncboard` call that package.
They stop joining `.agent-board` onto the process working directory.

`syncboard.WorkspaceDir` is the string `.agent-board` today.
After this plan, a workspace root is a project directory under XDG data.

Write JSON with the existing temp-file rename in `internal/syncboard/snapshot.go`.
Use that same write path for `board.json` and `projects.json`.

## Done when

- A new project writes under `~/.local/share/agent-board/projects/` with the default environment.
- Setting `XDG_DATA_HOME` to another absolute path moves that write.
- Starting Agent Board from a repo creates no `.agent-board/` directory in that repo.
- `internal/xdg` has tests for defaults, absolute overrides, and ignored relative values.
