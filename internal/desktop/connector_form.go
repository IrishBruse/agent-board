package desktop

import (
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/IrishBruse/agent-board/internal/syncboard"
)

func newConnectorFieldSignals() map[string]*ui.Signal[string] {
	return map[string]*ui.Signal[string]{
		"project": ui.NewSignal(""),
		"repo":    ui.NewSignal(""),
		"path":    ui.NewSignal(""),
	}
}

func applyRemoteConfigToForm(cfg syncboard.RemoteConfig, kind *ui.Signal[string], fields map[string]*ui.Signal[string]) {
	if cfg.Type != "" {
		kind.Set(cfg.Type)
	}
	if v, ok := fields["repo"]; ok {
		v.Set(cfg.Repo)
	}
	if v, ok := fields["project"]; ok {
		v.Set(cfg.Project)
	}
	if v, ok := fields["path"]; ok {
		v.Set(cfg.Path)
	}
}

func remoteConnectorForm(
	ws *syncboard.Dir,
	kind *ui.Signal[string],
	connectFields map[string]*ui.Signal[string],
	note *ui.Signal[string],
	connectRemote func() error,
	onSuccess func(),
	showDisconnect bool,
	disconnect func() error,
) {
	options := syncboard.UIConnectors()
	if len(options) == 0 {
		ui.Text("No backing connectors are available.")
		return
	}
	if ws == nil {
		ui.Text("Sync workspace is not available for this project.")
		return
	}
	ui.Dynamic(func() {
		if ws.HasRemote() {
			if cfg, err := ws.LoadRemote(); err == nil {
				if r, ok := syncboard.RemoteByType(cfg.Type); ok {
					ui.Text("Connected: " + r.DisplayName()).Style(s.FontSize(13), s.TextColor(s.Palette.Accent))
				}
			}
		}
	})
	ui.Text("Backing").Style(s.FontSize(14), s.FontWeight(s.Bold))
	ui.Text("Fetch and push cards against GitHub issues, Jira, or a JSON snapshot file.").Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
	ui.Dynamic(func() {
		selected := kind.Get()
		ui.Row().Style(s.Gap(6), s.Wrap(true)).Children(func() {
			for _, opt := range options {
				opt := opt
				style := toolbarControl
				if opt.Type() == selected {
					style = s.Of(toolbarControl, s.BorderColor(s.Palette.Accent), s.Background(s.Palette.SurfaceHover))
				}
				ui.Button(opt.DisplayName()).Style(style).OnClick(func() { kind.Set(opt.Type()) })
			}
		})
	})
	ui.Dynamic(func() {
		r, ok := syncboard.RemoteByType(kind.Get())
		if !ok {
			return
		}
		if hint := r.ConnectHint(); hint != "" {
			ui.Text(hint).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
		}
		for _, field := range r.ConnectFields() {
			field := field
			value, ok := connectFields[field.Key]
			if !ok {
				continue
			}
			ui.Text(field.Label).Style(s.FontSize(14), s.FontWeight(s.Bold))
			if field.Key == "path" {
				ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(8), s.Align(s.Center))).Children(func() {
					ui.TextInput(value).Placeholder(field.Placeholder).Style(s.Grow(1))
					ui.Button("Browse…").OnClick(func() {
						c := ui.Current()
						go func() {
							paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
								Title:   "Snapshot file",
								Filters: []mygo.FileFilter{{Name: "JSON", Extensions: []string{"json"}}},
							})
							if err != nil || len(paths) == 0 {
								return
							}
							c.Post(func() { value.Set(paths[0]) })
						}()
					})
				})
				continue
			}
			ui.TextInput(value).Placeholder(field.Placeholder)
		}
	})
	ui.Row().Style(s.Gap(8)).Children(func() {
		ui.PrimaryButton("Connect").OnClick(func() {
			r, ok := syncboard.RemoteByType(kind.Get())
			if !ok {
				note.Set("unknown connector type")
				return
			}
			values := connectFieldValues(r, connectFields)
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
			note.Set("Connected.")
			if onSuccess != nil {
				onSuccess()
			}
		})
		if showDisconnect {
			ui.Button("Use local board only").Disabled(func() bool {
				return ws == nil || !ws.HasRemote()
			}).OnClick(func() {
				if disconnect == nil {
					return
				}
				if err := disconnect(); err != nil {
					note.Set(err.Error())
					return
				}
				note.Set("Remote disconnected. The board uses local storage.")
				for _, sig := range connectFields {
					sig.Set("")
				}
			})
		}
	})
}

func connectFieldValues(r syncboard.Remote, fields map[string]*ui.Signal[string]) map[string]string {
	out := make(map[string]string)
	for _, field := range r.ConnectFields() {
		sig, ok := fields[field.Key]
		if !ok {
			continue
		}
		out[field.Key] = strings.TrimSpace(sig.Get())
	}
	return out
}