package desktop

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/IrishBruse/agent-board/internal/board"
	"github.com/IrishBruse/agent-board/internal/syncboard"
	"github.com/IrishBruse/agent-board/internal/syncboard/github"
)

var ticketMarkdown = &markdown.Options{LoadImage: github.LoadIssueImage}

func ticketDialog(open *ui.Signal[bool], ws *syncboard.Dir, selectedKey *ui.Signal[string], items *ui.Signal[[]board.Item], store board.Store, reload func()) {
	ui.Dialog(open, func(panel ui.Element) {
		panel.Style(s.Padding(20), s.Gap(12), s.Width(640), s.MaxHeight(720))
		loading := ui.NewSignal(false)
		errText := ui.NewSignal("")
		detail := ui.NewSignalFunc(syncboard.Ticket{}, func(a, b syncboard.Ticket) bool {
			return a.Key == b.Key && a.Title == b.Title && a.Body == b.Body && a.URL == b.URL
		})
		markdownBody := ui.NewMemo(func() string {
			if loading.Get() || errText.Get() != "" {
				return ""
			}
			return detail.Get().Body
		})

		load := func(row board.Item) {
			if row.Key == "" {
				return
			}
			c := ui.Current()
			loading.Set(true)
			errText.Set("")
			detail.Set(syncboard.Ticket{Key: row.Key, Title: row.Title, Status: string(row.Status), Labels: row.Labels})
			go func() {
				var ticket syncboard.Ticket
				var err error
				if ws != nil && ws.HasRemote() {
					ticket, err = ws.ViewTicket(row.Key)
				} else {
					ticket = localTicket(row)
				}
				c.Post(func() {
					loading.Set(false)
					if err != nil {
						errText.Set(err.Error())
						return
					}
					detail.Set(ticket)
				})
			}()
		}

		ui.Watch(func() string {
			if !open.Get() {
				return ""
			}
			return selectedKey.Get()
		}, func(key, prev string) {
			if key == "" || key == prev {
				return
			}
			load(findItem(items.Get(), key))
		})

		ui.Dynamic(func() {
			t := detail.Get()
			ui.Text(t.Key).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
			ui.Text(t.Title).Style(s.FontSize(20), s.FontWeight(s.Bold))
			if t.Status != "" {
				ui.Text(t.Status).Style(s.FontSize(14), s.TextColor(s.Palette.Accent))
			}
			if len(t.Labels) > 0 {
				ui.Row().Style(s.Gap(6), s.Wrap(true)).Children(func() {
					for _, label := range t.Labels {
						ui.Text(label).Style(tagStyle, s.FontSize(13))
					}
				})
			}
		})
		ui.Dynamic(func() {
			if loading.Get() {
				ui.Text("Loading…").Style(s.TextColor(s.Palette.TextMuted))
				return
			}
			if msg := errText.Get(); msg != "" {
				ui.Text(msg).Style(s.TextColor(s.Palette.Danger))
				return
			}
			ui.ScrollView().Style(s.Grow(1), s.MaxHeight(420)).Children(func() {
				markdown.View(markdownBody, ticketMarkdown).Style(s.Width(s.Fill))
			})
		})
		ui.Row().Style(s.Gap(8)).Children(func() {
			ui.Button("Open in browser").Disabled(func() bool {
				return detail.Get().URL == ""
			}).OnClick(func() {
				if url := detail.Get().URL; url != "" {
					ui.Current().OpenURL(url)
				}
			})
			ui.Spacer()
			ui.Dynamic(func() {
				row := findItem(items.Get(), selectedKey.Get())
				if row.Key == "" {
					return
				}
				if row.Archived {
					ui.Button("Unarchive").OnClick(func() {
						if store.SetArchived(row.Key, false) == nil {
							reload()
							load(findItem(items.Get(), row.Key))
						}
					})
				} else {
					ui.Button("Archive").OnClick(func() {
						if store.SetArchived(row.Key, true) == nil {
							reload()
							load(findItem(items.Get(), row.Key))
						}
					})
				}
			})
			ui.Button("Close").OnClick(func() { open.Set(false) })
		})
	})
}

func findItem(items []board.Item, key string) board.Item {
	for _, item := range items {
		if item.Key == key {
			return item
		}
	}
	return board.Item{Key: key}
}

func localTicket(row board.Item) syncboard.Ticket {
	body := row.Body
	if body == "" {
		body = "Connect a remote in Push… to load the full ticket from GitHub or Jira."
	}
	return syncboard.Ticket{
		Key:    row.Key,
		Title:  row.Title,
		Body:   body,
		Status: string(row.Status),
		Labels: append([]string(nil), row.Labels...),
	}
}