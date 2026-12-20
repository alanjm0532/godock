package app

import (
	appstyle "github.com/alanjm0532/godock/internal/style"
	"github.com/alanjm0532/godock/internal/util"
	"github.com/alanjm0532/godock/locales"
	pluginapi "github.com/alanjm0532/godock/pkg/plugin"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

var searchIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="11" cy="11" r="8"/><path d="m21 21-4.3-4.3"/></svg>`))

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
	vibrant := c.Vibrancy()
	c.Root().Style(appstyle.RootBackground(vibrant))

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
	ui.Shortcut(ui.Cmd, ui.KeyQ, mygo.App.Quit)

	ui.Column().Style(appstyle.Page).Children(func() {
		ui.Row().Style(appstyle.Search).Children(func() {
			ui.Icon(searchIcon).Style(appstyle.Glass)
			l.input = ui.TextInput(l.query).Placeholder(locales.SearchPlaceholder).OnSubmit(l.open).
				Label(locales.SearchPlaceholder).Style(appstyle.Input)
		})
		ui.Divider()
		ui.Box().Style(appstyle.ResultsBox).Children(func() {
			l.list = ui.List(l.results, func(result pluginapi.Result) string {
				return resultKey(result)
			}, l.row).Select(l.chosen).RowLabel(func(result pluginapi.Result) string {
				return result.Display.Title
			}).RowStyle(appstyle.RowStyle).OnActivate(func(pluginapi.Result) { l.open() }).Style(appstyle.List)
			ui.Show(func() bool { return len(l.results.Get()) == 0 }, func() {
				ui.Text(func() string {
					if l.loading.Get() {
						return locales.Searching()
					}
					return locales.NoResults()
				}).Style(appstyle.Empty)
			})
		})
		ui.Divider()
		ui.Row().Style(appstyle.Footer).Children(func() {
			ui.Text(func() string { return locales.ShortcutShowHide(util.Keys(l.shortcut)) }).Style(appstyle.HintExpanded)
			ui.Text(locales.KeyboardHints).Style(appstyle.Hint)
		})
	})
}

func (l *App) row(result pluginapi.Result, r ui.ListRow) {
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
