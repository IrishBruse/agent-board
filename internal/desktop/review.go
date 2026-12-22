package desktop

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/IrishBruse/agent-board/internal/syncboard"
)

func reviewDialog(open *ui.Signal[bool], ws *syncboard.Dir, connectRemote func() error, reloadBoard func()) {
	ui.Dialog(open, func(panel ui.Element) {
		panel.Style(s.Padding(20), s.Gap(12), s.Width(520))
		ui.Text("Review push").Style(s.FontSize(18), s.FontWeight(s.Bold))
		if ws == nil {
			ui.Text("Could not open " + syncboard.WorkspaceDir + " in this directory.")
			ui.Button("Close").OnClick(func() { open.Set(false) })
			return
		}
		remoteReady := ui.NewSignal(ws.HasRemote())
		ui.Show(remoteReady, func() {
			reviewPushBody(ws, reloadBoard, open)
		}, func() {
			remoteConnectBody(ws, remoteReady, connectRemote, open)
		})
	})
}

func remoteConnectBody(ws *syncboard.Dir, remoteReady *ui.Signal[bool], connectRemote func() error, open *ui.Signal[bool]) {
	options := syncboard.UIConnectors()
	if len(options) == 0 {
		ui.Text("No remotes are available.")
		ui.Button("Close").OnClick(func() { open.Set(false) })
		return
	}
	kind := ui.NewSignal(options[0].Type())
	project := ui.NewSignal("")
	repo := ui.NewSignal("")
	note := ui.NewSignal("")

	ui.Text("Connect a remote to fetch issues and review pushes here.")
	ui.Row().Style(s.Gap(8)).Children(func() {
		for _, opt := range options {
			opt := opt
			ui.Button(opt.DisplayName()).OnClick(func() { kind.Set(opt.Type()) })
		}
	})
	ui.Dynamic(func() {
		r, ok := syncboard.RemoteByType(kind.Get())
		if !ok {
			return
		}
		if hint := r.ConnectHint(); hint != "" {
			ui.Text(hint)
		}
		for _, field := range r.ConnectFields() {
			field := field
			ui.Text(field.Label).Style(s.FontSize(14), s.FontWeight(s.Bold))
			switch field.Key {
			case "project":
				ui.TextInput(project).Placeholder(field.Placeholder)
			case "repo":
				ui.TextInput(repo).Placeholder(field.Placeholder)
			}
		}
	})
	ui.Text(note).Style(s.TextColor(s.Palette.TextMuted))
	ui.Row().Style(s.Gap(8)).Children(func() {
		ui.PrimaryButton("Connect").OnClick(func() {
			r, ok := syncboard.RemoteByType(kind.Get())
			if !ok {
				note.Set("unknown remote type")
				return
			}
			values := connectFieldValues(r, project, repo)
			cfg, err := r.BuildConfig(values)
			if err != nil {
				note.Set(err.Error())
				return
			}
			if err := ws.SaveRemote(cfg); err != nil {
				note.Set(err.Error())
				return
			}
			if err := connectRemote(); err != nil {
				note.Set(err.Error())
				return
			}
			remoteReady.Set(true)
		})
		ui.Button("Close").OnClick(func() { open.Set(false) })
	})
}

func connectFieldValues(r syncboard.Remote, project, repo *ui.Signal[string]) map[string]string {
	out := make(map[string]string)
	for _, field := range r.ConnectFields() {
		switch field.Key {
		case "project":
			out[field.Key] = strings.TrimSpace(project.Get())
		case "repo":
			out[field.Key] = strings.TrimSpace(repo.Get())
		}
	}
	return out
}

func reviewPushBody(ws *syncboard.Dir, reloadBoard func(), open *ui.Signal[bool]) {
	plan, err := ws.Status()
	if err != nil {
		ui.Text(err.Error())
		return
	}
	changes := ui.NewSignalFunc(plan, nil)
	reviewed := ui.NewSignal(false)
	note := ui.NewSignal("")
	if cfg, err := ws.LoadRemote(); err == nil {
		if r, ok := syncboard.RemoteByType(cfg.Type); ok {
			if pushNote := r.PushNote(); pushNote != "" {
				ui.Text(pushNote)
			}
		}
	}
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
			c := ui.Current()
			note.Set("Pulling…")
			go func() {
				err := ws.FetchAndPull()
				c.Post(func() {
					if err != nil {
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
			}()
		})
		ui.Button("Close").OnClick(func() { open.Set(false) })
	})
}