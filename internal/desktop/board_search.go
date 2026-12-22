package desktop

import (
	"strings"

	"github.com/IrishBruse/agent-board/internal/board"
	"github.com/IrishBruse/agent-board/internal/project"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var headerSearchShell = s.Of(
	s.Width(s.Fill),
	s.Height(toolbarControlSize),
	s.MinHeight(toolbarControlSize),
	s.Padding(0, 10),
	s.Gap(8),
	s.Radius(9),
	s.Align(s.Center),
	s.BorderWidth(1),
	s.BorderColor(s.Palette.Border),
	s.Background(s.Palette.Surface),
	s.Hover(s.Background(s.Palette.SurfaceHover)),
	toolbarAnimate,
)

var headerSearchField = s.Of(
	s.Grow(1),
	s.BorderWidth(0),
	s.Background(s.Transparent),
	s.Padding(0),
	s.FontSize(13),
	s.MinWidth(0),
)

var searchResultRow = s.Of(
	s.Width(s.Fill),
	s.Padding(8, 10),
	s.Gap(8),
	s.Radius(7),
	s.Align(s.Center),
	s.Cursor(s.CursorPointer),
	s.Hover(s.Background(s.Palette.SurfaceHover)),
)

func boardHeaderSearch(
	query *ui.Signal[string],
	items *ui.Signal[[]board.Item],
	labelFilter *ui.Signal[[]string],
	projects *ui.Signal[[]project.Meta],
	activeProjectID *ui.Signal[string],
	onSelectProject func(string),
	openTicket func(board.Item),
) {
	resultsOpen := ui.NewSignal(false)
	var searchInput ui.Element

	focusSearch := func() {
		resultsOpen.Set(true)
		if searchInput.Valid() {
			searchInput.Focus()
		}
	}
	ui.Shortcut(ui.Cmd, ui.KeyK, focusSearch)
	ui.Shortcut(ui.Cmd, ui.KeyP, focusSearch)
	ui.Shortcut(ui.Cmd|ui.Shift, ui.KeyP, focusSearch)

	searchActive := ui.NewMemo(func() bool { return strings.TrimSpace(query.Get()) != "" })

	openFirstResult := func() {
		q := strings.TrimSpace(query.Peek())
		if q == "" {
			return
		}
		for _, p := range matchProjects(projects.Peek(), q) {
			if activeProjectID.Peek() != p.ID {
				onSelectProject(p.ID)
			}
			resultsOpen.Set(false)
			return
		}
		matched := board.MatchItems(items.Peek(), q, labelFilter.Peek())
		if len(matched) > 0 {
			openTicket(matched[0])
			resultsOpen.Set(false)
		}
	}

	shell := ui.Row().Style(s.Of(
		headerSearchShell,
		s.Dynamic(func() s.Attr {
			if resultsOpen.Get() || searchActive.Get() {
				return s.Of(s.BorderColor(s.Palette.Accent), s.Background(s.Palette.SurfaceHover))
			}
			return s.Attr{}
		}),
	)).Label("Header search").Children(func() {
		ui.Icon(searchIcon).Style(s.FontSize(15), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
		field := ui.TextInput(query).Placeholder("Search work items and projects").OnSubmit(openFirstResult).Style(headerSearchField)
		searchInput = field.Label("Search board")
		searchInput.OnFocus(func(on bool) {
			if on {
				resultsOpen.Set(true)
			}
		})
		ui.Dynamic(func() {
			if strings.TrimSpace(query.Get()) != "" {
				return
			}
			ui.Text(ui.ShortcutText(ui.Cmd, ui.KeyK)).Style(
				s.FontSize(11),
				s.TextColor(s.Palette.TextMuted),
				s.NoShrink(true),
				s.NoWrap(true),
			)
		})
	})

	ui.Popover(shell, resultsOpen, func(panel ui.Element) {
		panel.Style(s.Padding(8), s.Gap(6), s.Width(s.Fill), s.MaxHeight(360))
		ui.ScrollView().Style(s.MaxHeight(320)).Children(func() {
			ui.Column().Style(s.Gap(2), s.Width(s.Fill)).Children(func() {
				ui.Dynamic(func() {
					q := strings.TrimSpace(query.Get())
					matchedItems := board.MatchItems(items.Get(), q, labelFilter.Get())
					matchedProjects := matchProjects(projects.Get(), q)
					if q == "" {
						ui.Text("Type to search work items and projects").Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
						return
					}
					if len(matchedProjects) == 0 && len(matchedItems) == 0 {
						ui.Text("No results").Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
						return
					}
					if len(matchedProjects) > 0 {
						ui.Text("Projects").Style(s.FontSize(11), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted), s.Padding(4, 6))
						for _, p := range matchedProjects {
							row := p
							ui.ButtonBase().Label("Project " + row.Name).Style(searchResultRow).OnClick(func() {
								if activeProjectID.Peek() != row.ID {
									onSelectProject(row.ID)
								}
								resultsOpen.Set(false)
							}).Children(func() {
								ui.Icon(folderIcon).Style(s.FontSize(15), s.TextColor(s.Palette.TextMuted))
								ui.Column().Style(s.Of(s.Grow(1), s.Gap(1), s.MinWidth(0))).Children(func() {
									ui.Text(row.Name).Style(s.FontSize(13), s.FontWeight(s.Medium), s.NoWrap(true))
									ui.Text(row.Root).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
								})
							})
						}
					}
					if len(matchedItems) > 0 {
						ui.Text("Work items").Style(s.FontSize(11), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted), s.Padding(4, 6))
						for _, item := range matchedItems {
							row := item
							ui.ButtonBase().Label("Work item " + row.Key).Style(searchResultRow).OnClick(func() {
								openTicket(row)
								resultsOpen.Set(false)
							}).Children(func() {
								ui.Icon(taskKindIcon(row)).Style(s.FontSize(15), s.TextColor(s.Palette.TextMuted))
								ui.Column().Style(s.Of(s.Grow(1), s.Gap(2), s.MinWidth(0))).Children(func() {
									ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
										ui.Text(row.Key).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
										if row.Archived {
											ui.Text("Archived").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
										}
									})
									ui.Text(row.Title).Style(s.FontSize(13), s.FontWeight(s.Medium), s.NoWrap(true))
								})
							})
						}
					}
				})
			})
		})
	}, ui.Placement{Side: ui.SideBottom, Offset: 6, MatchWidth: true})
}

func matchProjects(all []project.Meta, q string) []project.Meta {
	q = strings.ToLower(strings.TrimSpace(q))
	if q == "" {
		return nil
	}
	var out []project.Meta
	for _, p := range all {
		if strings.Contains(strings.ToLower(p.Name), q) || strings.Contains(strings.ToLower(p.Root), q) {
			out = append(out, p)
		}
	}
	return out
}
