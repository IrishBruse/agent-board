# How to review a remote push

A create on the remote adds a work item or issue you cannot undo from Agent Board.
A status change can move again.
Push runs only in the Agent Board window, after you check **I reviewed this plan**.
`agent-board sync push` does not send anything.

Connector setup and column rules:

- [File](connectors/file.md)
- [GitHub](connectors/github.md)
- [Jira](connectors/jira.md)
- [Connectors overview](connectors/README.md)

## Connect a remote

1. Start Agent Board from the directory where you want `.agent-board/`.

```sh
just install
just run
```

2. Click **Push…**, choose **File**, **GitHub**, or **Jira**, and click **Connect** (see the connector pages for auth and fields).

3. Click **Fetch**.
   The dialog lists the plan.
   Fetch writes `upstream.json` in the project's sync directory (under XDG data) and does not change the board.

4. Click **Pull into board** when the plan is empty.
   The columns then show the working copy in that directory's `working.json`.

Drag a card to change its status in that file.
The next **Push…** lists the transition.

## Send the plan

1. Click **Push…**.
2. Read each row.
   A row marked `IRREVERSIBLE` is a create.
3. Check **I reviewed this plan**.
   **Push** stays off until the box is checked and the plan has at least one row.
4. Click **Push**.

Exact `acli` and `gh` commands for each connector are in [Jira](connectors/jira.md#push-behavior) and [GitHub](connectors/github.md#push-behavior).

`agent-board sync status` prints the same plan and does not send it.

## File remote

The file connector is documented in [connectors/file.md](connectors/file.md).
You can connect it in **Push…** or with `agent-board sync init file <path>`.
