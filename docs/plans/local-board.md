# Make a local board you can actually use

A simple Jira clone needs more than four columns of sample cards.
On a local project, you and an agent must be able to create a work item, read it, change its fields, move it, and delete it, and those edits must still be there tomorrow.

Remote-backed projects keep the current rule: GitHub and Jira own create, and **Push…** still reviews irreversible creates.
This plan is the local store that makes the product usable before any remote is connected.

## Card fields

Keep the fields `board.Item` already has, and treat them as editable:

| Field | Use |
| --- | --- |
| `Key` | Stable id, assigned at create, such as `NSMBU-1` |
| `Title` | Required summary |
| `Body` | Markdown description |
| `Labels` | Short tags already drawn on the card |
| `Status` | One of `To Do`, `In Progress`, `In Review`, `Done` |

`board.Store` today exposes `List` and `Move`.
Extend it with `Get`, `Create`, `Update`, and `Delete`.
The disk store and the synced store both implement the new methods.
On a synced store, `Create` still writes a local card with `Local: true`, which is what `syncboard.Dir.AddLocalCard` already does.

## Window

Wire the controls that already exist in `internal/desktop/view.go`:

- **Add work item** and **New task** open a create form: title, body, labels, status.
  Status defaults to the column when the click came from that column.
- Card click already opens the ticket dialog.
  For a local card, load title, body, labels, and status from the store.
  Drop the placeholder that tells you to connect a remote.
- The ticket dialog gains edit and delete for local cards.
- Drag between columns keeps calling `Move`.

Empty columns stay empty until someone adds a card.
The plus control on the right of the column row can stay unused in this plan.

Search and filter stay later work.
Leave those toolbar buttons disabled until a later plan, so a click does not look like a successful no-op.

## CLI

Keep `board list` and `board move`.
Add the commands an agent needs without the window:

| Command | Effect |
| --- | --- |
| `board show <key>` | Prints key, status, title, labels, and body |
| `board create <title>` | Creates a card in `To Do`, prints the new key |
| `board edit <key>` | Updates title, body, or labels from flags |
| `board delete <key>` | Removes the card |

`board create` accepts `--status`, `--body`, and `--label`.
Matching for status stays case-insensitive, with hyphens allowed, as `parseStatus` already does.

## Keys

On create, read `nextKey` from `project.json`, assign `<prefix>-<n>`, increment `nextKey`, and save.
Deleting a card does not reuse its number.

## Done when

- From the window, you can add a card, open it, edit the body, drag it to **In Progress**, and see the same card after restart.
- From the repo directory, `board create`, `board show`, `board move`, and `board delete` do the same work with no window.
- A new project shows zero cards.
- `go test ./...` covers create, edit, move, delete, and key assignment on the disk store.
