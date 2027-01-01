package app

import (
	pluginapi "github.com/alanjm0532/godock/internal/app/entity"
	appstyle "github.com/alanjm0532/godock/internal/style"
	"github.com/alanjm0532/godock/internal/util"
	"github.com/alanjm0532/godock/locales"
	"github.com/egoist/mygo/ui"
)

func (l *App) view() {
	c := ui.Current()
	ui.WatchFunc(l.query.Get, func(query, _ string) {
		l.coordinator.QueryChanged(query)
	}, func(a, b string) bool { return a == b })
	ui.WatchFunc(l.results.Get, func(results, _ []pluginapi.Result) {
		if len(results) > 0 {
			l.chosen.Set(resultKey(results[0]))
		} else {
			l.chosen.Set("")
		}
	}, equalResults)
	c.Root().Style(appstyle.SearchPanelStyle(c))

	ui.Shortcut(0, ui.KeyEscape, func() {
		if l.query.Peek() != "" {
			l.query.Set("")
		} else {
			l.hide()
		}
	})
	ui.Shortcut(0, ui.KeyDown, func() { l.move(1) })
	ui.Shortcut(0, ui.KeyUp, func() { l.move(-1) })
	ui.Shortcut(0, ui.KeyEnter, l.open)
	ui.Column().Style(appstyle.Page).DragWindow().Children(func() {
		ui.Show(l.searchOpen.Get, func() {
			ui.Row().Style(appstyle.Search).Children(func() {
				ui.Icon(appstyle.SearchIcon).Style(appstyle.Glass)
				ui.TextInput(l.query).Placeholder(locales.SearchPlaceholder).OnSubmit(l.open).
					Label(locales.SearchPlaceholder).Style(appstyle.Input).AutoFocus()
			})
		})
		ui.Divider()
		ui.Box().Style(appstyle.ResultsBox).Children(func() {
			l.list = ui.List(l.results, resultKey, l.row).Select(l.chosen).RowLabel(func(result pluginapi.Result) string {
				return result.Display.Title
			}).RowStyle(appstyle.RowStyle).Style(appstyle.List)
			ui.Show(func() bool { return len(l.results.Get()) == 0 }, func() {
				ui.Text(locales.NoResults()).Style(appstyle.Empty)
			})
		})
		ui.Divider()
		ui.Row().Style(appstyle.Footer).Children(func() {
			ui.Show(func() bool { return l.shortcut.Get() != "" }, func() {
				ui.Text(func() string {
					return locales.ShortcutShowHide(util.Keys(l.shortcut.Get()))
				}).Style(appstyle.HintExpanded)
			}, func() {
				ui.Spacer()
			})
			ui.Row().Style(appstyle.FooterActions).Children(func() {
				ui.Text(locales.KeyboardHints).Style(appstyle.Hint)
				ui.Button("").Children(func() {
					ui.Icon(appstyle.SettingsIcon).Style(appstyle.FooterIcon)
				}).Style(appstyle.FooterButton).Label(locales.OpenSettings()).OnClick(func() {
					l.hide()
					l.OpenSettings()
				})
			})
		})
	})
}

func (l *App) row(result pluginapi.Result, r ui.ListRow) {
	r.Element().OnClick(func() {
		l.chosen.Set(resultKey(result))
		l.open()
	})
	display := result.Display
	ui.Row().Style(appstyle.SelectedRow(r.Selected)).Children(func() {
		if bitmap := l.iconOf(display.Icon); bitmap != nil {
			ui.Image(bitmap).Style(appstyle.Icon)
		} else {
			ui.Avatar(display.Title, nil).Style(appstyle.Icon)
		}
		ui.Column().Style(appstyle.Names).Children(func() {
			ui.Text(display.Title).Style(appstyle.Name)
			if display.Mode != pluginapi.DisplayModeSingleLine {
				ui.Text(display.Subtitle).Style(appstyle.Place)
			}
		})
	})
}
