package desktop

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"hello-native/internal/syncboard"
)

func reviewDialog(open *ui.Signal[bool], ws *syncboard.Dir, reloadBoard func()) {
	ui.Dialog(open, func(panel ui.Element) {
		panel.Style(s.Padding(20), s.Gap(12), s.Width(520))
		ui.Text("Review push").Style(s.FontSize(18), s.FontWeight(s.Bold))
		if ws == nil {
			ui.Text("Connect a remote with board sync init, then start Localboard again.")
			ui.Button("Close").OnClick(func() { open.Set(false) })
			return
		}
		plan, err := ws.Status()
		if err != nil {
			ui.Text(err.Error())
			return
		}
		changes := ui.NewSignalFunc(plan, nil)
		reviewed := ui.NewSignal(false)
		note := ui.NewSignal("")
		ui.Text("Jira uses acli. Log in with acli jira auth login. The CLI cannot push.")
		ui.Button("Fetch").OnClick(func() {
			c := ui.Current()
			note.Set("Fetching…")
			go func() {
				_, err := ws.Fetch()
				c.Post(func() {
					if err != nil {
						note.Set(err.Error())
						return
					}
					next, err := ws.Status()
					if err != nil {
						note.Set(err.Error())
						return
					}
					reviewed.Set(false)
					changes.Set(next)
					note.Set("Fetched upstream. The board is unchanged.")
				})
			}()
		})
		ui.Dynamic(func() {
			rows := changes.Get()
			ui.Column().Style(s.Gap(6), s.Width(s.Fill)).Children(func() {
				if len(rows) == 0 {
					ui.Text("Working copy matches upstream.")
					return
				}
				for _, row := range rows {
					line := row.Summary
					style := s.Of(s.FontSize(14))
					if row.Irreversible {
						line = "IRREVERSIBLE  " + line
						style = s.Of(s.FontSize(14), s.TextColor(s.Palette.Danger))
					}
					ui.Text(line).Style(style)
				}
			})
		})
		ui.Checkbox(reviewed, "I reviewed this plan")
		ui.Text(note).Style(s.TextColor(s.Palette.TextMuted))
		ui.Row().Style(s.Gap(8)).Children(func() {
			ui.PrimaryButton("Push").Disabled(func() bool {
				return !reviewed.Get() || len(changes.Get()) == 0
			}).OnClick(func() {
				c := ui.Current()
				note.Set("Pushing…")
				go func() {
					_, err := ws.Push(true)
					c.Post(func() {
						if err != nil {
							note.Set(err.Error())
							return
						}
						reloadBoard()
						open.Set(false)
					})
				}()
			})
			ui.Button("Pull into board").OnClick(func() {
				if err := ws.Pull(); err != nil {
					note.Set(err.Error())
					return
				}
				reloadBoard()
				next, err := ws.Status()
				if err != nil {
					note.Set(err.Error())
					return
				}
				reviewed.Set(false)
				changes.Set(next)
				note.Set("Board now matches upstream.")
			})
			ui.Button("Close").OnClick(func() { open.Set(false) })
		})
	})
}
