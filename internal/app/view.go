package app

import (
	"log"
	"slices"

	pluginapi "github.com/alanjm0532/godock/internal/app/entity"
	appstyle "github.com/alanjm0532/godock/internal/style"
	"github.com/alanjm0532/godock/internal/util"
	"github.com/alanjm0532/godock/locales"
	"github.com/egoist/mygo/ui"
)

type inlineResultView struct {
	key    string
	render func()
}

func (l *App) view() {
	c := ui.Current()
	ui.WatchFunc(l.query.Get, func(query, _ string) {
		l.inlineView.Set(nil)
		l.coordinator.QueryChanged(query)
	}, func(a, b string) bool { return a == b })
	ui.Watch(l.chosen.Get, func(_, _ string) {
		l.inlineView.Set(nil)
	})
	c.Root().Style(appstyle.SearchPanelStyle(c)).OnKey(l.onResultKey)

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

func (l *App) onResultKey(key ui.KeyEvent) bool {
	if key.Key != ui.KeyTab || key.Mods != 0 {
		return false
	}
	query := l.query.Peek()
	if query != l.resultQuery {
		return false
	}
	results := l.results.Peek()
	i := l.selectedResultIndex(results)
	if i < 0 {
		return false
	}
	result := results[i]
	handler := l.coordinator.tabPressHandler(result.PluginID)
	if handler == nil {
		return false
	}
	response := handler.OnTabPress(pluginapi.TabPressRequest{
		Query:  query,
		Result: result,
	})
	switch response.Action {
	case pluginapi.TabPressRefreshResult:
		if response.Result == nil {
			return false
		}
		replacement := *response.Result
		replacement.PluginID = result.PluginID
		replacement.UniqueKey = result.UniqueKey
		replacement.Index = result.Index
		updated := slices.Clone(results)
		updated[i] = replacement
		l.inlineView.Set(nil)
		l.results.Set(updated)
	case pluginapi.TabPressCustomAction:
		if response.HideWindow {
			l.hide()
		}
		if response.Run != nil {
			if err := response.Run(); err != nil {
				log.Printf("execute %s Tab action for %s: %v", result.PluginID, result.Display.Title, err)
			}
		}
		return true
	case pluginapi.TabPressShowInline:
		if response.Render == nil {
			l.inlineView.Set(nil)
		} else {
			l.inlineView.Set(&inlineResultView{key: resultKey(result), render: response.Render})
			l.list.ScrollTo(i, 0)
		}
	default:
		return false
	}
	return true
}

func (l *App) row(result pluginapi.Result, r ui.ListRow) {
	key := resultKey(result)
	r.Element().OnClick(func() {
		l.chosen.Set(key)
		l.open()
	})
	display := result.Display
	ui.Column().Children(func() {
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
		ui.DynamicOn(func() *inlineResultView {
			view := l.inlineView.Get()
			if view != nil && view.key == key {
				return view
			}
			return nil
		}, func(view *inlineResultView) {
			if view != nil {
				// Clicks on the inline view's background belong to the view.
				ui.Column().Style(appstyle.ResultDetails).OnClick(func() {}).Children(view.render)
			}
		})
	})
}
