package desktop

import (
	"strings"

	"github.com/IrishBruse/agent-board/internal/syncboard"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type ProjectSettings struct {
	Name         string
	KeyPrefix    string
	UsesRepoFile bool
}

func projectSettingsDialog(
	open *ui.Signal[bool],
	ws *syncboard.Dir,
	load func() (ProjectSettings, error),
	save func(name, keyPrefix string) error,
	connectRemote func() error,
	disconnectRemote func() error,
) {
	ui.Dialog(open, func(panel ui.Element) {
		panel.Style(s.Padding(20), s.Gap(12), s.Width(520), s.MaxHeight(720))
		name := ui.NewSignal("")
		keyPrefix := ui.NewSignal("")
		repoFile := ui.NewSignal(false)
		errText := ui.NewSignal("")
		loaded := ui.NewSignal(false)
		defaultKind := ""
		if opts := syncboard.UIConnectors(); len(opts) > 0 {
			defaultKind = opts[0].Type()
		}
		kind := ui.NewSignal(defaultKind)
		connectFields := newConnectorFieldSignals()
		connectorNote := ui.NewSignal("")

		ui.Watch(func() bool { return open.Get() }, func(on, prev bool) {
			if !on {
				loaded.Set(false)
				return
			}
			if on == prev && loaded.Peek() {
				return
			}
			c := ui.Current()
			go func() {
				st, err := load()
				c.Post(func() {
					if err != nil {
						errText.Set(err.Error())
						return
					}
					name.Set(st.Name)
					keyPrefix.Set(st.KeyPrefix)
					repoFile.Set(st.UsesRepoFile)
					errText.Set("")
					connectorNote.Set("")
					if ws != nil && ws.HasRemote() {
						if cfg, err := ws.LoadRemote(); err == nil {
							applyRemoteConfigToForm(cfg, kind, connectFields)
						}
					}
					loaded.Set(true)
				})
			}()
		})

		ui.ScrollView().Style(s.Grow(1)).Children(func() {
			ui.Column().Style(s.Gap(12), s.Width(s.Fill)).Children(func() {
				ui.Text("Project settings").Style(s.FontSize(18), s.FontWeight(s.Bold))
				ui.Text("General").Style(s.FontSize(14), s.FontWeight(s.Bold))
				ui.Show(repoFile, func() {
					ui.Text("Name and prefix are saved to .agent-board/project.json.").Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
				}, func() {
					ui.Text("Name and prefix are saved in local Agent Board data.").Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
				})
				ui.Text("Display name").Style(s.FontSize(14), s.FontWeight(s.Bold))
				ui.TextInput(name).Placeholder("Project name")
				ui.Text("Issue key prefix").Style(s.FontSize(14), s.FontWeight(s.Bold))
				ui.TextInput(keyPrefix).Placeholder("AGENT")
				remoteConnectorForm(ws, kind, connectFields, connectorNote, connectRemote, nil, true, disconnectRemote)
				ui.Dynamic(func() {
					msg := errText.Get()
					if msg == "" {
						msg = connectorNote.Get()
					}
					if msg == "" {
						return
					}
					color := s.Palette.TextMuted
					if errText.Get() != "" {
						color = s.Palette.Danger
					}
					ui.Text(msg).Style(s.TextColor(color), s.FontSize(13))
				})
			})
		})
		ui.Row().Style(s.Gap(8), s.Justify(s.End)).Children(func() {
			ui.Button("Cancel").OnClick(func() {
				errText.Set("")
				connectorNote.Set("")
				open.Set(false)
			})
			ui.PrimaryButton("Save").Disabled(func() bool {
				return strings.TrimSpace(name.Get()) == "" || strings.TrimSpace(keyPrefix.Get()) == ""
			}).OnClick(func() {
				n := strings.TrimSpace(name.Peek())
				k := strings.TrimSpace(keyPrefix.Peek())
				if err := save(n, k); err != nil {
					errText.Set(err.Error())
					return
				}
				errText.Set("")
				connectorNote.Set("")
				open.Set(false)
			})
		})
	})
}
