package desktop

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"hello-native/internal/board"
)

var columns = []board.Status{board.ToDo, board.InProgress, board.InReview, board.Done}

var toolbarButton = s.Of(
	s.Padding(9, 12),
	s.Radius(9),
	s.Hover(s.Background(s.Palette.SurfaceHover)),
	s.Pressed(s.Background(s.Palette.SurfacePressed)),
	ui.Animate(&ui.Transition{Animation: ui.Snappy, Colors: true}),
)

var iconButton = s.Of(
	s.Width(34),
	s.Height(34),
	s.Align(s.Center),
	s.Justify(s.Center),
	s.Radius(9),
	s.Background(s.Palette.Background),
	s.Hover(s.Background(s.Palette.SurfaceHover)),
	s.Pressed(s.Background(s.Palette.SurfacePressed)),
	s.Cursor(s.CursorPointer),
	ui.Animate(&ui.Transition{Animation: ui.Snappy, Colors: true}),
)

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

func BoardView(store board.Store, registerRefresh func(func())) func() {
	return func() {
		items := ui.NewSignalFunc(store.List(), nil)
		registerRefresh(func() { items.Set(store.List()) })
		ui.Column().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Gap(16), s.Background(s.Palette.Background))).Children(func() {
			header()
			ui.Row().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Gap(14), s.Padding(16), s.Overflow(s.ScrollX))).Children(func() {
				for _, column := range columns {
					boardColumn(items, store, column)
				}
				ui.Box().Style(s.Of(s.Width(42), s.Height(s.Fill), s.Align(s.Center), s.Padding(8))).Children(func() {
					ui.Text("+").Style(s.FontSize(24))
				})
			})
		})
	}
}

func header() {
	ui.Row().Style(s.Of(s.Width(s.Fill), s.Height(68), s.Padding(16), s.Gap(10), s.Align(s.Center), s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border))).Children(func() {
		ui.Text("◫").Style(s.FontSize(20), s.TextColor(s.Palette.Accent))
		ui.Text("Board").Style(s.FontSize(18), s.FontWeight(s.Bold))
		ui.Text("49").Style(s.Of(s.Padding(3, 8), s.Radius(999), s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Accent), s.FontSize(13), s.FontWeight(s.Bold)))
		ui.Spacer()
		ui.Button("▤  Kanban").Style(toolbarButton).OnClick(func() {})
		ui.Button("⌕").Style(iconButton, s.FontSize(20)).OnClick(func() {})
		ui.Button("☷").Style(iconButton).OnClick(func() {})
		ui.PrimaryButton("Add work item").OnClick(func() {})
	})
}

func boardColumn(items *ui.Signal[[]board.Item], store board.Store, column board.Status) {
	over := ui.NewSignal(false)
	col := ui.Column().Style(
		s.Grow(1), s.MinWidth(270), s.MaxWidth(430), s.Height(s.Fill), s.Gap(12), s.Padding(12), s.Radius(12),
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
	itemCount := ui.NewMemo(func() int { return board.Count(items.Get(), column) })
	col.Children(func() {
		ui.Row().Style(s.Of(s.Width(s.Fill), s.Height(36), s.Gap(8), s.Align(s.Center))).Children(func() {
			ui.Text(statusIcon(column)).Style(s.FontSize(16))
			ui.Text(string(column)).Style(s.FontSize(16), s.FontWeight(s.Bold), s.NoWrap(true))
			ui.Textf("%d", itemCount).Style(s.FontSize(13), s.NoWrap(true))
			ui.Spacer()
			ui.Button("＋").Style(iconButton, s.FontSize(18), s.Padding(0)).OnClick(func() {})
			ui.Button("⋯").Style(iconButton, s.FontSize(22), s.Padding(0)).OnClick(func() {})
		})
		ui.ScrollView().Style(s.Grow(1)).Children(func() {
			ui.Dynamic(func() {
				ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(10))).Children(func() {
					for _, item := range items.Get() {
						if item.Status == column {
							card(item)
						}
					}
					if column != board.InReview {
						ui.Button("＋  New task").Style(s.Of(s.Width(s.Fill), s.Padding(10), s.Radius(7), s.TextColor(s.Palette.TextMuted), s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)), s.Cursor(s.CursorPointer))).OnClick(func() {})
					}
				})
			})
		})
	})
	col.OnDragOver(func(_ board.Item, hovering bool) { over.Set(hovering) })
	col.OnDrop(func(item board.Item, _ ui.Point) {
		if store.Move(item.Key, column) == nil {
			items.Set(store.List())
		}
	})
}

func card(item board.Item) {
	ui.Column().Style(taskCard).Drag(item).Children(func() {
		ui.Row().Style(s.Of(s.Gap(8), s.Align(s.Center))).Children(func() {
			ui.Text("#").Style(s.FontSize(13), s.FontWeight(s.Bold), s.TextColor(s.Palette.TextMuted))
			ui.Text(item.Key).Style(s.FontSize(13))
		})
		ui.Text(item.Title).Style(s.FontSize(16), s.FontWeight(s.Bold))
		ui.Row().Style(s.Of(s.Gap(6), s.Wrap(true))).Children(func() {
			ui.Text("▤  ▮▮▮").Style(tagStyle)
			for _, label := range item.Labels {
				ui.Text("● " + label).Style(tagStyle)
			}
		})
	})
}

func statusIcon(column board.Status) string {
	switch column {
	case board.ToDo:
		return "◯"
	case board.Done:
		return "✓"
	default:
		return "◷"
	}
}
