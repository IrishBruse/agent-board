package desktop

import (
	"slices"
	"time"

	"github.com/IrishBruse/agent-board/internal/board"
	"github.com/IrishBruse/agent-board/internal/project"
	"github.com/IrishBruse/agent-board/internal/syncboard"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const boardReloadEvery = 400 * time.Millisecond

var columns = []board.Status{board.ToDo, board.InProgress, board.InReview, board.Done}

const toolbarControlSize = 34

var toolbarAnimate = ui.Animate(&ui.Transition{Animation: ui.Snappy, Colors: true})

var toolbarControl = s.Of(
	s.Height(toolbarControlSize),
	s.MinHeight(toolbarControlSize),
	s.Padding(0, 12),
	s.Gap(6),
	s.Radius(9),
	s.Align(s.Center),
	s.Justify(s.Center),
	s.FontSize(13),
	s.FontWeight(s.Medium),
	s.NoShrink(true),
	s.BorderWidth(1),
	s.BorderColor(s.Palette.Border),
	s.Background(s.Palette.Surface),
	s.Hover(s.Background(s.Palette.SurfaceHover)),
	s.Pressed(s.Background(s.Palette.SurfacePressed)),
	toolbarAnimate,
)

// Icons size from FontSize, not Width/Height (see ui.iconState.measureContent).
var toolbarIcon = s.Of(s.FontSize(16), s.TextColor(s.Palette.Text))

var toolbarIconControl = s.Of(
	toolbarControl,
	s.Width(toolbarControlSize),
	s.Padding(0),
	s.Gap(0),
)

var toolbarPrimaryControl = s.Of(
	toolbarControl,
	s.Padding(0, 14),
	s.BorderWidth(0),
	s.Background(s.Palette.Accent),
	s.TextColor(s.Palette.AccentText),
	s.Hover(s.Background(s.Palette.AccentHover)),
	s.Pressed(s.Background(s.Palette.AccentPressed)),
)

var columnIconButton = s.Of(
	s.Width(28),
	s.Height(28),
	s.Padding(0),
	s.Gap(0),
	s.Align(s.Center),
	s.Justify(s.Center),
	s.Radius(7),
	s.Background(s.Transparent),
	s.Hover(s.Background(s.Palette.SurfaceHover)),
	s.Pressed(s.Background(s.Palette.SurfacePressed)),
	s.Cursor(s.CursorPointer),
	ui.Animate(&ui.Transition{Animation: ui.Snappy, Colors: true}),
)

var taskKindIconStyle = s.Of(s.FontSize(18), s.TextColor(s.Palette.TextMuted))

var taskCard = s.Of(
	s.Width(s.Fill),
	s.Padding(12),
	s.Gap(8),
	s.Radius(9),
	s.Background(s.Palette.Background),
	s.BorderWidth(1),
	s.BorderColor(s.Palette.Border),
	s.Cursor(s.CursorGrab),
	s.Hover(s.Background(s.Palette.SurfaceHover), s.BorderColor(s.Palette.Accent), s.Y(-1), s.Shadow(s.BoxShadow{Y: 2, Blur: 8, Color: s.RGBA(25, 30, 45, 0.10)})),
	s.Pressed(s.Cursor(s.CursorGrabbing), s.Background(s.Palette.SurfacePressed), s.Y(0)),
	ui.Animate(&ui.Transition{Animation: ui.Snappy, Colors: true, Position: true, Pose: true}),
)

var tagStyle = s.Of(
	s.Padding(4, 7),
	s.Radius(6),
	s.Background(s.Palette.Surface),
	s.TextColor(s.Palette.TextMuted),
	s.Hover(s.Background(s.Palette.SurfaceHover)),
)

func BoardView(
	store *StoreSwitch,
	ws *ui.Signal[*syncboard.Dir],
	projectTitle *ui.Signal[string],
	activeProjectID *ui.Signal[string],
	projects *ui.Signal[[]project.Meta],
	onSelectProject func(string),
	onAddProject func(),
	connectRemote func() error,
	loadSettings func() (ProjectSettings, error),
	saveSettings func(name, keyPrefix string) error,
	disconnectRemote func() error,
	registerRefresh func(func()),
) func() {
	return func() {
		items := ui.NewSignalFunc(store.List(), itemsEqual)
		boardQuery := ui.NewSignal("")
		labelFilter := ui.NewSignalFunc([]string(nil), slices.Equal)
		projectFilter := ui.NewSignal("")
		createOpen := ui.NewSignal(false)
		createStatus := ui.NewSignal(board.ToDo)
		refresh := func() {
			store.ReloadSynced()
			items.Set(store.List())
		}
		registerRefresh(refresh)
		watchBoardStore(refresh)
		reviewOpen := ui.NewSignal(false)
		settingsOpen := ui.NewSignal(false)
		pullNote := ui.NewSignal("")
		remoteLinked := ui.NewMemo(func() bool {
			w := ws.Get()
			return w != nil && w.HasRemote()
		})
		linkRemote := func() error {
			return connectRemote()
		}
		ticketOpen := ui.NewSignal(false)
		selectedKey := ui.NewSignal("")
		openTicket := func(item board.Item) {
			selectedKey.Set(item.Key)
			ticketOpen.Set(true)
		}
		openCreate := func(status board.Status) {
			createStatus.Set(status)
			createOpen.Set(true)
		}
		sidebarWidth := ui.NewSignal(sidebarDefaultWidth)
		ui.Split(sidebarWidth, func() {
			projectSidebar(activeProjectID, projects, projectFilter, onSelectProject, onAddProject)
		}, func() {
			ui.Dynamic(func() {
				if activeProjectID.Get() == "" {
					projectListSurface(projects, onSelectProject, onAddProject)
					return
				}
				ui.Column().Style(s.Of(s.Grow(1), s.Height(s.Fill), s.Gap(16), s.MinWidth(0))).Children(func() {
					ui.Dynamic(func() {
						header(reviewOpen, settingsOpen, ws.Get(), projectTitle, remoteLinked, pullNote, refresh, boardQuery, labelFilter, items, projects, activeProjectID, onSelectProject, openTicket, createOpen, openCreate)
						reviewDialog(reviewOpen, ws.Get(), linkRemote, refresh)
						projectSettingsDialog(settingsOpen, ws.Get(), loadSettings, saveSettings, linkRemote, disconnectRemote)
						ticketDialog(ticketOpen, ws.Get(), selectedKey, items, store, refresh)
						createWorkItemDialog(createOpen, createStatus, store, refresh)
					})
					ui.Row().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Gap(14), s.Padding(16), s.Overflow(s.ScrollX))).Children(func() {
						for _, column := range columns {
							boardColumn(items, boardQuery, labelFilter, store, column, openTicket, openCreate)
						}
						ui.Box().Style(s.Of(s.Width(42), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center))).Children(func() {
							ui.Icon(plusIcon).Style(s.FontSize(22), s.TextColor(s.Palette.TextMuted))
						})
					})
				})
			})
		}).Reset(sidebarDefaultWidth).Limits(ui.SplitLimits{
			FirstMin:  sidebarMinWidth,
			FirstMax:  sidebarMaxWidth,
			SecondMin: 400,
		}).Style(s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background)))
	}
}

func projectListSurface(
	projects *ui.Signal[[]project.Meta],
	onSelectProject func(string),
	onAddProject func(),
) {
	ui.Column().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Grow(1), s.Padding(40), s.Gap(20), s.Align(s.Center), s.Justify(s.Center))).Children(func() {
		ui.Icon(boardIcon).Style(s.FontSize(40), s.TextColor(s.Palette.Accent))
		ui.Text("Open a project").Style(s.FontSize(22), s.FontWeight(s.Bold))
		ui.Text("Choose a project from the sidebar, or add a repository.").Style(s.FontSize(14), s.TextColor(s.Palette.TextMuted))
		ui.Column().Style(s.Of(s.Width(420), s.MaxWidth(s.Fill), s.Gap(8), s.Padding(8, 0))).Children(func() {
			ui.Dynamic(func() {
				for _, row := range projects.Get() {
					p := row
					ui.ButtonBase().Label(p.Name).Style(sidebarProjectRow).OnClick(func() {
						onSelectProject(p.ID)
					}).Children(func() {
						ui.Icon(folderIcon).Style(s.FontSize(17), s.TextColor(s.Palette.TextMuted))
						ui.Column().Style(s.Of(s.Grow(1), s.Gap(2), s.MinWidth(0))).Children(func() {
							ui.Text(p.Name).Style(s.FontSize(14), s.FontWeight(s.Medium), s.NoWrap(true))
							ui.Text(p.Root).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
						})
					})
				}
			})
			ui.Button("Add project").Style(toolbarPrimaryControl).OnClick(onAddProject)
		})
	})
}

func header(
	reviewOpen *ui.Signal[bool],
	settingsOpen *ui.Signal[bool],
	ws *syncboard.Dir,
	projectTitle *ui.Signal[string],
	remoteLinked *ui.Memo[bool],
	pullNote *ui.Signal[string],
	reloadBoard func(),
	boardQuery *ui.Signal[string],
	labelFilter *ui.Signal[[]string],
	items *ui.Signal[[]board.Item],
	projects *ui.Signal[[]project.Meta],
	activeProjectID *ui.Signal[string],
	onSelectProject func(string),
	openTicket func(board.Item),
	createOpen *ui.Signal[bool],
	openCreate func(board.Status),
) {
	filterOpen := ui.NewSignal(false)
	filterActive := ui.NewMemo(func() bool { return len(labelFilter.Get()) > 0 })
	ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(0), s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border))).Children(func() {
		ui.Row().Style(s.Of(s.Width(s.Fill), s.Height(68), s.Padding(16), s.Gap(16), s.Align(s.Center))).Children(func() {
			ui.Row().Style(s.Of(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(10), s.Align(s.Center), s.Justify(s.Start))).Children(func() {
				ui.Icon(boardIcon).Style(s.FontSize(22), s.TextColor(s.Palette.Accent))
				ui.Text(projectTitle).Style(s.FontSize(18), s.FontWeight(s.Bold), s.NoWrap(true))
				ui.ButtonBase().Label("Project settings").Style(toolbarIconControl).OnClick(func() {
					settingsOpen.Set(true)
				}).Children(func() {
					ui.Icon(settingsIcon).Style(toolbarIcon)
				})
				ui.Dynamic(func() {
					n := pullNote.Get()
					if n == "" {
						return
					}
					ui.Text(n).Style(s.Of(s.Padding(3, 8), s.Radius(999), s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.TextMuted), s.FontSize(13), s.MaxWidth(360), s.NoWrap(true)))
				})
			})
			ui.Box().Style(s.Of(s.Width(440), s.MaxWidth(s.Fill), s.MinWidth(180), s.Shrink(1), s.Align(s.Center), s.Justify(s.Center))).Children(func() {
				boardHeaderSearch(boardQuery, items, labelFilter, projects, activeProjectID, onSelectProject, openTicket)
			})
			ui.Row().Style(s.Of(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(6), s.Align(s.Center), s.Justify(s.End))).Children(func() {
				ui.Button("Pull").Style(toolbarControl).Disabled(func() bool {
					return !remoteLinked.Get()
				}).OnClick(func() {
					runConnectorPull(ws, reloadBoard, pullNote.Set)
				})
				ui.Button("Push").Style(toolbarControl).OnClick(func() { reviewOpen.Set(true) })
				filterBtn := ui.ButtonBase().Label("Filter").Style(toolbarIconControl, s.Dynamic(func() s.Attr {
					if filterActive.Get() {
						return s.Of(s.BorderColor(s.Palette.Accent), s.Background(s.Palette.SurfaceHover))
					}
					return s.Attr{}
				})).OnClick(func() { filterOpen.Set(!filterOpen.Peek()) }).Children(func() {
					ui.Icon(filterIcon).Style(toolbarIcon)
				})
				boardFilterPopover(filterBtn, filterOpen, items, labelFilter)
				ui.PrimaryButton("Add work item").Style(toolbarPrimaryControl).OnClick(func() {
					openCreate(board.ToDo)
				})
			})
		})
	})
}

func boardColumn(
	allItems *ui.Signal[[]board.Item],
	boardQuery *ui.Signal[string],
	labelFilter *ui.Signal[[]string],
	store board.Store,
	column board.Status,
	openTicket func(board.Item),
	openCreate func(board.Status),
) {
	over := ui.NewSignal(false)
	col := ui.Column().Style(
		// Basis(0) so every column gets the same flex share instead of sizing to content.
		s.Grow(1), s.Shrink(0), s.Basis(0), s.MinWidth(270), s.MaxWidth(430), s.Height(s.Fill), s.Gap(12), s.Padding(12), s.Radius(12),
		// Keep the border width constant so the drag-over highlight doesn't
		// change the column's outer size and move its neighbors.
		s.Background(s.Palette.Surface), s.BorderWidth(2), s.BorderColor(s.Palette.Border),
		s.Dynamic(func() s.Attr {
			if over.Get() {
				return s.Of(s.BorderColor(s.Palette.Accent), s.Background(s.Palette.SurfaceHover))
			}
			return s.Attr{}
		}),
		ui.Animate(&ui.Transition{Animation: ui.Snappy, Colors: true}),
	)
	columnItems := func() []board.Item {
		return board.ColumnItems(allItems.Get(), boardQuery.Get(), labelFilter.Get(), column)
	}
	itemCount := ui.NewMemo(func() int { return len(columnItems()) })
	col.Children(func() {
		ui.Row().Style(s.Of(s.Width(s.Fill), s.Height(36), s.Gap(8), s.Align(s.Center))).Children(func() {
			ui.Icon(statusIcon(column)).Style(s.FontSize(16), s.TextColor(s.Palette.TextMuted))
			ui.Text(string(column)).Style(s.FontSize(16), s.FontWeight(s.Bold), s.NoWrap(true))
			ui.Textf("%d", itemCount).Style(s.FontSize(13), s.NoWrap(true), s.TextColor(s.Palette.TextMuted))
			ui.Spacer()
			ui.ButtonBase().Label("Add task").Style(columnIconButton).OnClick(func() {
				openCreate(column)
			}).Children(func() {
				ui.Icon(plusIcon).Style(s.FontSize(16))
			})
			if column == board.Done {
				ui.ButtonBase().Label("Done column menu").Style(columnIconButton).PopoverMenuButton(func(m *ui.Menu) {
					m.Item("Archive all").Disabled(!hasUnarchivedDone(store)).OnClick(func() {
						archiveUnarchivedDone(store)
						allItems.Set(store.List())
					})
				}, ui.PopoverMenuButtonOptions{
					Placement: ui.Placement{Align: s.End},
				}).Children(func() {
					ui.Icon(dotsIcon).Style(s.FontSize(16))
				})
			} else {
				ui.ButtonBase().Label("Column menu").Style(columnIconButton).OnClick(func() {}).Children(func() {
					ui.Icon(dotsIcon).Style(s.FontSize(16))
				})
			}
		})
		ui.ScrollView().Style(s.Grow(1)).Children(func() {
			ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(10), s.PaddingTop(8))).Children(func() {
				ui.For(
					columnItems,
					func(item board.Item) string { return item.Key },
					func(item board.Item) { card(item, openTicket) },
				)
				if column != board.InReview {
					ui.Button("").Label("New task").Style(s.Of(s.Width(s.Fill), s.Padding(10), s.Radius(7), s.Gap(6), s.TextColor(s.Palette.TextMuted), s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)), s.Cursor(s.CursorPointer))).OnClick(func() {
						openCreate(column)
					}).Children(func() {
						ui.Icon(plusIcon).Style(s.FontSize(14))
						ui.Text("New task")
					})
				}
			})
		})
	})
	col.OnDragOver(func(_ board.Item, hovering bool) { over.Set(hovering) })
	col.OnDrop(func(item board.Item, _ ui.Point) {
		if store.Move(item.Key, column) == nil {
			allItems.Set(store.List())
		}
	})
}

func card(item board.Item, openTicket func(board.Item)) {
	row := item
	ui.Column().Style(taskCard).Drag(item).OnClick(func() { openTicket(row) }).Children(func() {
		ui.Row().Style(s.Of(s.Gap(6), s.Align(s.Center))).Children(func() {
			ui.Icon(taskKindIcon(item)).Style(taskKindIconStyle)
			ui.Text(item.Key).Style(s.FontSize(13))
		})
		ui.Text(item.Title).Style(s.FontSize(16), s.FontWeight(s.Bold))
		if item.Archived {
			ui.Text("Archived").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		}
		ui.Row().Style(s.Of(s.Gap(6), s.Wrap(true), s.Align(s.Center))).Children(func() {
			ui.Row().Style(s.Of(tagStyle, s.Gap(4), s.Align(s.Center))).Children(func() {
				ui.Icon(checklistIcon).Style(s.FontSize(12))
			})
			for _, label := range item.Labels {
				ui.Row().Style(s.Of(tagStyle, s.Gap(4), s.Align(s.Center))).Children(func() {
					ui.Icon(tagDotIcon).Style(s.FontSize(8), s.TextColor(s.Palette.Accent))
					ui.Text(label)
				})
			}
		})
	})
}

func hasUnarchivedDone(store board.Store) bool {
	for _, item := range store.List() {
		if item.Status == board.Done && !item.Archived {
			return true
		}
	}
	return false
}

func archiveUnarchivedDone(store board.Store) {
	for _, item := range store.List() {
		if item.Status == board.Done && !item.Archived {
			_ = store.SetArchived(item.Key, true)
		}
	}
}

func statusIcon(column board.Status) *ui.SVG {
	switch column {
	case board.ToDo:
		return todoIcon
	case board.InProgress:
		return inProgressIcon
	case board.InReview:
		return inReviewIcon
	case board.Done:
		return doneIcon
	default:
		return todoIcon
	}
}

// watchBoardStore reloads the Kanban when the CLI or another process writes
// tickets or board.json. `just dev` and the installed CLI use different
// single-instance locks, so forwarded commands are not enough on their own.
func watchBoardStore(refresh func()) {
	c := ui.Current()
	var cancel func()
	var schedule func()
	schedule = func() {
		cancel = c.After(boardReloadEvery, func() {
			refresh()
			schedule()
		})
	}
	schedule()
	ui.OnCleanup(func() {
		if cancel != nil {
			cancel()
		}
	})
}

func itemsEqual(a, b []board.Item) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if !itemEqual(a[i], b[i]) {
			return false
		}
	}
	return true
}

func itemEqual(a, b board.Item) bool {
	return a.Key == b.Key && a.Title == b.Title && a.Body == b.Body &&
		a.Status == b.Status && a.Archived == b.Archived && slices.Equal(a.Labels, b.Labels)
}
