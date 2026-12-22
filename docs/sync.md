# How to review a remote push

A create adds a Jira work item. You cannot undo that create. A status change can move again. Push runs only in the Localboard window, after you check **I reviewed this plan**. `board sync push` does not send anything.

Jira calls go through [Atlassian CLI](https://developer.atlassian.com/cloud/acli/) (`acli`). Localboard does not read an API token.

## Connect Jira

1. Log in once on this machine:

```sh
acli jira auth login
```

2. Point the workspace at the project key. Start the window from that directory.

```sh
go run ./cmd/board sync init jira SCRUM
go run ./cmd/localboard
```

3. Click **Push…**. Click **Fetch**. The dialog lists the plan. Fetch writes `.localboard/upstream.json` and does not change the board.

4. Click **Pull into board** when the plan is empty. The columns then show the working copy in `.localboard/working.json`.

Drag a card to change its status in that file. The next **Push…** lists the transition.

## Send the plan

1. Click **Push…**.
2. Read each row. A row marked `IRREVERSIBLE` is a create. `acli jira workitem create` runs for that row.
3. Check **I reviewed this plan**. **Push** stays off until the box is checked and the plan has at least one row.
4. Click **Push**.

A transition runs `acli jira workitem transition --status` with the column name (`To Do`, `In Progress`, `In Review`, or `Done`). A title change runs `acli jira workitem edit --summary`.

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

Open Localboard, then use **Fetch** and **Pull into board** in **Push…**.
