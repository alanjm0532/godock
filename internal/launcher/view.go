package launcher

import (
	"slices"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var searchIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="11" cy="11" r="8"/><path d="m21 21-4.3-4.3"/></svg>`))

func (l *Launcher) view() {
	c := ui.Current()
	l.results = ui.NewMemoFunc(func() []mygo.InstalledApp { return filter(l.apps.Get(), l.query.Get()) }, slices.Equal)
	// The first result is chosen as the results change.
	ui.WatchFunc(l.results.Get, func(r, _ []mygo.InstalledApp) {
		if len(r) > 0 {
			l.chosen.Set(r[0].Path)
		} else {
			l.chosen.Set("")
		}
	}, slices.Equal)
	vibrant := c.Vibrancy()
	c.Root().Style(s.Dynamic(func() s.Attr {
		if vibrant.Get() {
			return s.Background(s.Transparent) // the material shows through
		}
		return s.Attr{}
	}))
	// An Escape left to the panel clears the query, or hides the panel.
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

	ui.Column().Style(page).Children(func() {
		ui.Row().Style(search).Children(func() {
			ui.Icon(searchIcon).Style(glass)
			// The input takes Enter while it has the focus, before the
			// shortcut above.
			l.input = ui.TextInput(l.query).Placeholder("Search apps").OnSubmit(l.open).
				Label("Search apps").Style(input)
		})
		ui.Divider()
		ui.Box().Style(results).Children(func() {
			l.list = ui.List(l.results, func(a mygo.InstalledApp) string { return a.Path }, l.row).
				Select(l.chosen).RowLabel(func(a mygo.InstalledApp) string { return a.Name }).
				RowStyle(rowStyle).OnActivate(func(mygo.InstalledApp) { l.open() }).Style(list)
			ui.Show(func() bool { return len(l.results.Get()) == 0 }, func() {
				ui.Text(func() string {
					if l.loading.Get() {
						return "Finding apps…"
					}
					return "No apps found"
				}).Style(empty)
			})
		})
		ui.Divider()
		ui.Row().Style(footer).Children(func() {
			ui.Text(keys(l.shortcut)+" to show or hide").Style(hint, s.Grow(1))
			ui.Text("↑↓ Choose   ↵ Open   esc Close").Style(hint)
		})
	})
}

// row shows an app with its icon, its name, and where it is.
func (l *Launcher) row(app mygo.InstalledApp, r ui.ListRow) {
	ui.Row().Style(s.Dynamic(func() s.Attr {
		if r.Selected() {
			return rowChosen
		}
		return row
	})).Children(func() {
		if bitmap := l.iconOf(app); bitmap != nil {
			ui.Image(bitmap).Style(icon)
		} else {
			ui.Avatar(app.Name, nil).Style(icon) // its initial
		}
		ui.Column().Style(names).Children(func() {
			ui.Text(app.Name).Style(name)
			ui.Text(where(app)).Style(place)
		})
	})
}
