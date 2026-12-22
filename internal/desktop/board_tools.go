package desktop

import (
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/IrishBruse/agent-board/internal/board"
)

func boardSearchPopover(anchor ui.Element, open *ui.Signal[bool], query *ui.Signal[string]) {
	ui.Popover(anchor, open, func(panel ui.Element) {
		panel.Style(s.Padding(12), s.Gap(8), s.Width(300))
		ui.Text("Search work items").Style(s.FontSize(13), s.FontWeight(s.Medium))
		ui.TextInput(query).Placeholder("Title, key, or label")
		ui.Row().Style(s.Gap(8), s.Justify(s.End)).Children(func() {
			ui.Button("Clear").OnClick(func() {
				query.Set("")
				open.Set(false)
			})
		})
	})
}

func boardFilterPopover(anchor ui.Element, open *ui.Signal[bool], items *ui.Signal[[]board.Item], selected *ui.Signal[[]string]) {
	ui.Popover(anchor, open, func(panel ui.Element) {
		panel.Style(s.Padding(12), s.Gap(8), s.Width(260), s.MaxHeight(360))
		ui.Text("Filter by label").Style(s.FontSize(13), s.FontWeight(s.Medium))
		ui.ScrollView().Style(s.MaxHeight(240)).Children(func() {
			ui.Column().Style(s.Gap(4), s.Width(s.Fill)).Children(func() {
				ui.Dynamic(func() {
					labels := board.DistinctLabels(items.Get())
					if len(labels) == 0 {
						ui.Text("No labels on this board").Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
						return
					}
					sel := selected.Get()
					for _, label := range labels {
						label := label
						on := slices.Contains(sel, label)
						rowStyle := s.Of(
							s.Width(s.Fill),
							s.Padding(8, 10),
							s.Gap(8),
							s.Radius(7),
							s.Align(s.Center),
							s.Cursor(s.CursorPointer),
							s.Hover(s.Background(s.Palette.SurfaceHover)),
						)
						if on {
							rowStyle = s.Of(rowStyle, s.Background(s.Palette.SurfaceHover))
						}
						ui.ButtonBase().Label(label).Style(rowStyle).OnClick(func() {
							cur := selected.Peek()
							if slices.Contains(cur, label) {
								selected.Set(removeString(cur, label))
							} else {
								selected.Set(append(append([]string(nil), cur...), label))
							}
						}).Children(func() {
							if on {
								ui.Icon(checklistIcon).Style(s.FontSize(14), s.TextColor(s.Palette.Accent))
							} else {
								ui.Box().Style(s.Width(14), s.Height(14))
							}
							ui.Text(label).Style(s.FontSize(13))
						})
					}
				})
			})
		})
		ui.Row().Style(s.Gap(8), s.Justify(s.End)).Children(func() {
			ui.Button("Clear").OnClick(func() {
				selected.Set(nil)
				open.Set(false)
			})
		})
	})
}

func createWorkItemDialog(open *ui.Signal[bool], defaultStatus *ui.Signal[board.Status], store *StoreSwitch, reload func()) {
	ui.Dialog(open, func(panel ui.Element) {
		panel.Style(s.Padding(20), s.Gap(12), s.Width(420))
		title := ui.NewSignal("")
		errText := ui.NewSignal("")
		ui.Text("Add work item").Style(s.FontSize(18), s.FontWeight(s.Bold))
		ui.TextInput(title).Placeholder("Title")
		ui.Dynamic(func() {
			msg := errText.Get()
			if msg == "" {
				return
			}
			ui.Text(msg).Style(s.TextColor(s.Palette.Danger), s.FontSize(13))
		})
		ui.Row().Style(s.Gap(8), s.Justify(s.End)).Children(func() {
			ui.Button("Cancel").OnClick(func() {
				errText.Set("")
				title.Set("")
				open.Set(false)
			})
			ui.PrimaryButton("Add").Disabled(func() bool {
				return strings.TrimSpace(title.Get()) == ""
			}).OnClick(func() {
				t := strings.TrimSpace(title.Peek())
				st := defaultStatus.Peek()
				if st == "" {
					st = board.ToDo
				}
				if _, err := store.Create(t, st); err != nil {
					errText.Set(err.Error())
					return
				}
				errText.Set("")
				title.Set("")
				open.Set(false)
				reload()
			})
		})
	})
}

func removeString(list []string, value string) []string {
	out := list[:0]
	for _, v := range list {
		if v != value {
			out = append(out, v)
		}
	}
	return out
}