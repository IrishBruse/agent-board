package desktop

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/IrishBruse/agent-board/internal/project"
)

var sidebarShell = s.Of(
	s.Width(248),
	s.Height(s.Fill),
	s.Padding(14, 12),
	s.Gap(14),
	s.BorderWidth(0, 1, 0, 0),
	s.BorderColor(s.Palette.Border),
	s.Background(s.RGBA(30, 32, 40, 0.55).Over(s.Palette.Surface)),
)

var sidebarSearch = s.Of(
	s.Width(s.Fill),
	s.Padding(9, 10),
	s.Gap(8),
	s.Radius(9),
	s.Align(s.Center),
	s.Background(s.RGBA(0, 0, 0, 0.22).Over(s.Palette.Background)),
	s.BorderWidth(1),
	s.BorderColor(s.Palette.Border),
)

var sidebarNavItem = s.Of(
	s.Width(s.Fill),
	s.Padding(8, 10),
	s.Gap(10),
	s.Radius(9),
	s.Align(s.Center),
	s.Cursor(s.CursorPointer),
	s.Hover(s.Background(s.RGBA(255, 255, 255, 0.06).Over(s.Palette.SurfaceHover))),
	ui.Animate(&ui.Transition{Animation: ui.Snappy, Colors: true}),
)

var sidebarNavActive = s.Of(
	s.Background(s.RGBA(255, 255, 255, 0.10).Over(s.Palette.SurfaceHover)),
)

var sidebarProjectRow = s.Of(
	sidebarNavItem,
	s.Justify(s.Start),
)

func projectSidebar(
	activeID *ui.Signal[string],
	projects *ui.Signal[[]project.Meta],
	filter *ui.Signal[string],
	onSelect func(string),
	onAdd func(),
) {
	projectsOpen := ui.NewSignal(true)
	ui.Column().Style(sidebarShell).Children(func() {
		ui.Row().Style(sidebarSearch).Children(func() {
			ui.Icon(searchIcon).Style(s.FontSize(15), s.TextColor(s.Palette.TextMuted))
			ui.TextInput(filter).Placeholder("Search").Style(s.Grow(1), s.BorderWidth(0), s.Background(s.Transparent), s.Padding(0))
		})
		ui.Row().Style(s.Of(sidebarNavItem, sidebarNavActive)).Children(func() {
			ui.Icon(boardIcon).Style(s.FontSize(17), s.TextColor(s.Palette.Text))
			ui.Text("Board").Style(s.FontSize(14), s.FontWeight(s.Medium))
		})
		ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(4))).Children(func() {
			ui.Collapsible("Projects", projectsOpen, func() {
				ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(2))).Children(func() {
					ui.Dynamic(func() {
						q := strings.ToLower(strings.TrimSpace(filter.Get()))
						for _, p := range projects.Get() {
							if q != "" && !strings.Contains(strings.ToLower(p.Name), q) && !strings.Contains(strings.ToLower(p.Root), q) {
								continue
							}
							row := p
							active := activeID.Get() == row.ID
							style := sidebarProjectRow
							if active {
								style = s.Of(sidebarProjectRow, sidebarNavActive)
							}
							ui.ButtonBase().Label(row.Name).Style(style).OnClick(func() {
								if activeID.Peek() != row.ID {
									onSelect(row.ID)
								}
							}).Children(func() {
								ui.Icon(folderIcon).Style(s.FontSize(16), s.TextColor(s.Palette.TextMuted))
								ui.Column().Style(s.Of(s.Grow(1), s.Gap(2), s.MinWidth(0))).Children(func() {
									ui.Text(row.Name).Style(s.FontSize(14), s.FontWeight(s.Medium), s.NoWrap(true))
									ui.Text(row.Root).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
								})
							})
						}
					})
					ui.ButtonBase().Label("Add project").Style(s.Of(sidebarProjectRow, s.TextColor(s.Palette.TextMuted), s.Hover(s.TextColor(s.Palette.Text)))).OnClick(onAdd).Children(func() {
						ui.Icon(plusIcon).Style(s.FontSize(16))
						ui.Text("Add project").Style(s.FontSize(14))
					})
				})
			})
		})
	})
}

// ProjectMetaEqual compares project lists for ui.NewSignalFunc.
func ProjectMetaEqual(a, b []project.Meta) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}