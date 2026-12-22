# File connector

The file connector mirrors a Kanban board from a JSON snapshot on disk.
Use it for local workflows, fixtures, or trying fetch and pull before you connect Jira or GitHub.

## Connect

1. Open **Push…** in Agent Board.
2. Choose **File** and click **Connect**.
3. Enter the path to a snapshot file, or click **Browse…** to pick a `.json` file.

You can also link a file remote from the shell:

```sh
just install
agent-board sync init file /path/to/board-snapshot.json
```

That writes `remote.json` in the per-project sync directory under your XDG data path (resolved from the git repo root of your current directory).

## Snapshot format

The file is the same JSON shape as the project's `upstream.json` snapshot:

```json
{
  "cards": [
    {
      "key": "DEMO-1",
      "title": "Example card",
      "status": "To Do",
      "labels": ["MVP"]
    }
  ]
}
```

`status` uses the board column names: `To Do`, `In Progress`, `In Review`, or `Done`.

If the file does not exist yet, **Fetch** treats upstream as empty until you add cards locally and **Push** creates the file.

## Fetch, pull, and push

**Fetch** reads the snapshot into `upstream.json` in the project's XDG sync directory.
It does not change the board.

**Pull into board** copies upstream into that directory's `working.json` when the plan is empty or matches upstream.

Drag cards in the window or edit `working.json`, then open **Push…** again.
**Push** writes the working copy back to the snapshot file (atomic replace via a `.tmp` file).

Rows marked `IRREVERSIBLE` are new cards that were not in the last fetch.
For a file remote that only means a new entry in the JSON file, not an API create on Jira or GitHub.
