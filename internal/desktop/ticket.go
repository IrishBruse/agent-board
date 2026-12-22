package desktop

import (
	"strings"

	"github.com/IrishBruse/agent-board/internal/board"
	"github.com/IrishBruse/agent-board/internal/syncboard"
	"github.com/IrishBruse/agent-board/internal/syncboard/github"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
)

var ticketMarkdown = &markdown.Options{LoadImage: github.LoadIssueImage}

func ticketDialog(open *ui.Signal[bool], ws *syncboard.Dir, selectedKey *ui.Signal[string], items *ui.Signal[[]board.Item], store board.Store, reload func()) {
	ui.Dialog(open, func(panel ui.Element) {
		panel.Style(s.Padding(20), s.Gap(12), s.Width(640), s.MaxHeight(720))
		loading := ui.NewSignal(false)
		errText := ui.NewSignal("")
		editing := ui.NewSignal(false)
		editTitle := ui.NewSignal("")
		editBody := ui.NewSignal("")
		editLabels := ui.NewSignal("")
		confirmDelete := ui.NewSignal(false)
		detail := ui.NewSignalFunc(syncboard.Ticket{}, func(a, b syncboard.Ticket) bool {
			return a.Key == b.Key && a.Title == b.Title && a.Body == b.Body && a.URL == b.URL
		})
		markdownBody := ui.NewMemo(func() string {
			if loading.Get() || errText.Get() != "" || editing.Get() {
				return ""
			}
			return detail.Get().Body
		})

		beginEdit := func(t syncboard.Ticket, row board.Item) {
			title := t.Title
			body := t.Body
			if body == "No description." {
				body = ""
			}
			if item, err := store.Get(row.Key); err == nil {
				if item.Body != "" {
					body = item.Body
				}
				title = item.Title
				t.Labels = item.Labels
			}
			editTitle.Set(title)
			editBody.Set(body)
			editLabels.Set(strings.Join(t.Labels, ", "))
			editing.Set(true)
			errText.Set("")
		}

		load := func(row board.Item) {
			if row.Key == "" {
				return
			}
			c := ui.Current()
			loading.Set(true)
			errText.Set("")
			editing.Set(false)
			detail.Set(syncboard.Ticket{Key: row.Key, Title: row.Title, Status: string(row.Status), Labels: row.Labels})
			go func() {
				var ticket syncboard.Ticket
				var err error
				if ws != nil && ws.HasRemote() && !localBoardCard(ws, row.Key) {
					ticket, err = ws.ViewTicket(row.Key)
				} else {
					ticket, err = ticketFromStore(store, row)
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
		ui.WatchFunc(func() board.Item {
			if !open.Get() {
				return board.Item{}
			}
			return findItem(items.Get(), selectedKey.Get())
		}, func(row, prev board.Item) {
			if row.Key == "" || itemEqual(row, prev) {
				return
			}
			load(row)
		}, itemEqual)

		ui.Dynamic(func() {
			if editing.Get() {
				row := findItem(items.Get(), selectedKey.Get())
				ui.Text(row.Key).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
				ui.TextInput(editTitle).Placeholder("Title")
				ui.TextInput(editLabels).Placeholder("Labels (comma-separated)")
				return
			}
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
			if editing.Get() {
				ui.TextArea(editBody).Placeholder("Description").Style(s.Grow(1), s.MinHeight(200), s.MaxHeight(420))
				return
			}
			ui.ScrollView().Style(s.Grow(1), s.MaxHeight(420)).Children(func() {
				markdown.View(markdownBody, ticketMarkdown).Style(s.Width(s.Fill))
			})
		})
		ui.Row().Style(s.Gap(8)).Children(func() {
			ui.Button("Open in browser").Disabled(func() bool {
				return editing.Get() || detail.Get().URL == ""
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
				if editing.Get() {
					ui.Button("Cancel").OnClick(func() {
						editing.Set(false)
						errText.Set("")
					})
					ui.PrimaryButton("Save").Disabled(func() bool {
						return strings.TrimSpace(editTitle.Get()) == ""
					}).OnClick(func() {
						row := findItem(items.Get(), selectedKey.Get())
						item := row
						if full, err := store.Get(row.Key); err == nil {
							item = full
						}
						item.Title = strings.TrimSpace(editTitle.Peek())
						item.Body = editBody.Peek()
						item.Labels = parseLabelList(editLabels.Peek())
						if err := store.Update(item); err != nil {
							errText.Set(err.Error())
							return
						}
						editing.Set(false)
						errText.Set("")
						reload()
						load(findItem(items.Get(), row.Key))
					})
					return
				}
				if localBoardCard(ws, row.Key) {
					ui.Button("Edit").OnClick(func() {
						beginEdit(detail.Get(), row)
					})
					ui.Button("Delete").OnClick(func() { confirmDelete.Set(true) })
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
		ui.AlertDialog(confirmDelete, "Delete this work item?", "This cannot be undone.",
			ui.AlertButton{Label: "Cancel"},
			ui.AlertButton{Label: "Delete", Destructive: true, OnClick: func() {
				key := selectedKey.Peek()
				if err := store.Delete(key); err != nil {
					errText.Set(err.Error())
					return
				}
				reload()
				open.Set(false)
			}})
	})
}

func localBoardCard(ws *syncboard.Dir, key string) bool {
	if ws == nil || !ws.HasRemote() {
		return true
	}
	return strings.HasPrefix(key, "local/")
}

func parseLabelList(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	var labels []string
	for _, part := range strings.Split(raw, ",") {
		if label := strings.TrimSpace(part); label != "" {
			labels = append(labels, label)
		}
	}
	return labels
}

func ticketFromStore(store board.Store, row board.Item) (syncboard.Ticket, error) {
	item, err := store.Get(row.Key)
	if err != nil {
		return localTicket(row), nil
	}
	return localTicket(item), nil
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
		body = "No description."
	}
	return syncboard.Ticket{
		Key:    row.Key,
		Title:  row.Title,
		Body:   body,
		Status: string(row.Status),
		Labels: append([]string(nil), row.Labels...),
	}
}
