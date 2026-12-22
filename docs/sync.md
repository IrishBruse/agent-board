# How to review a remote push

A create adds a Jira work item. You cannot undo that create. A status change can move again. Push runs only in the Agent Board window, after you check **I reviewed this plan**. `board sync push` does not send anything.

Jira calls go through [Atlassian CLI](https://developer.atlassian.com/cloud/acli/) (`acli`). Agent Board does not read an API token.

## Connect a remote

1. Start Agent Board from the directory where you want `.agent-board/`.

```sh
go run ./cmd/agent-board
```

2. Click **Push…**, choose **Jira** or **GitHub**, and click **Connect**.

| Remote | Log in once | Setup in the dialog |
| --- | --- | --- |
| Jira | `acli jira auth login` | Project key (for example `SCRUM`) |
| GitHub | `gh auth login` | Repository `owner/repo` |

3. Click **Fetch**. The dialog lists the plan. Fetch writes `.agent-board/upstream.json` and does not change the board.

4. Click **Pull into board** when the plan is empty. The columns then show the working copy in `.agent-board/working.json`.

GitHub columns map to issue labels named `To Do`, `In Progress`, `In Review`, and `Done`. Closed issues appear in **Done**.

Drag a card to change its status in that file. The next **Push…** lists the transition.

## Send the plan

1. Click **Push…**.
2. Read each row. A row marked `IRREVERSIBLE` is a create. `acli jira workitem create` runs for that row.
3. Check **I reviewed this plan**. **Push** stays off until the box is checked and the plan has at least one row.
4. Click **Push**.

Jira transitions call `acli jira workitem transition --status` with the column name. Title changes call `acli jira workitem edit --summary`.

GitHub transitions update labels and close or reopen issues. Title changes call `gh issue edit --title`.

`board sync status` prints the same plan and does not send it.

## File remote

A file remote skips `acli`. Use it to see the dialog before you connect Jira.

```sh
go run ./cmd/board sync init file remote-board.json
```

`remote-board.json` is a snapshot:

```json
{
  "cards": [
    {"key": "SCRUM-1", "title": "Existing issue", "status": "To Do"}
  ]
}
```

Open Agent Board, then use **Fetch** and **Pull into board** in **Push…**.
