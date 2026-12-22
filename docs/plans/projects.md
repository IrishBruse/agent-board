# Give each repo its own project

A project is one board bound to one directory on disk.
The usual directory is a git repo root.
When an agent works in `/home/econn/git/nsmbu-recomp`, that agent reads and writes the `nsmbu-recomp` project.
When the same agent later works in `/home/econn/git/agent-board`, it uses a different project.

## Identity

Resolve the project root from a starting directory, which is the process working directory unless a command passes another path:

1. Walk from the starting directory toward `/`.
2. If a `.git` file or directory appears, that directory is the root.
   A `.git` file covers worktrees and submodules.
3. If no git metadata appears, the starting directory itself is the root.
4. Canonicalize the root with `filepath.EvalSymlinks` and `filepath.Abs`.

Two paths that resolve to the same canonical root are the same project.
A command run from `/home/econn/git/nsmbu-recomp/src` still belongs to `/home/econn/git/nsmbu-recomp`.

The project id is the directory base name, a hyphen, and eight hex characters of a SHA-256 of the canonical root.
Example: `nsmbu-recomp-3f8a1c2e`.
The hash keeps two repos named `app` from sharing a directory.
The base name keeps the folder readable in `~/.local/share/agent-board/projects/`.

## Files

`projects.json` in the XDG data directory:

```json
{
  "projects": [
    {
      "id": "nsmbu-recomp-3f8a1c2e",
      "name": "nsmbu-recomp",
      "root": "/home/econn/git/nsmbu-recomp",
      "keyPrefix": "NSMBU"
    }
  ]
}
```

`project.json` inside the project directory repeats those fields and stores `nextKey`, the next local issue number.

`name` defaults to the directory base name.
`keyPrefix` defaults to the first hyphen-separated word of that name, uppercased, letters and digits only, at most eight characters.
`nsmbu-recomp` becomes `NSMBU`.
Local cards use keys such as `NSMBU-1`.
Remote cards keep the keys the remote already assigned (`#144` on GitHub, `SCRUM-8` on Jira).

## Create on first use

The first `board list` or window open for a root creates the project if it is missing.
Creation writes `project.json`, an empty `board.json`, and an entry in `projects.json`.
The sample `SCRUM-*` cards in `internal/board.sampleItems` go away.
A new local board starts empty.

Opening a project never copies cards from another project.

## Lookup API

Add `internal/project` with:

- `ResolveRoot(start string) (string, error)`
- `Open(root string) (*Project, error)` that creates on first use
- `List() ([]Project, error)` for the project list window
- `LoadBoard` and `SaveBoard` against `board.json`

`board.Store` stays the UI and CLI boundary.
A disk-backed store implements `List` and `Move` by reading and writing that project's `board.json`.

## Done when

- `ResolveRoot` from `/home/econn/git/nsmbu-recomp` and from a subdirectory of that repo returns the same canonical root.
- Two different repos produce two project directories.
- A first open of a new root creates an empty board and a `projects.json` row.
- Restarting the process loads the same cards for that root.
