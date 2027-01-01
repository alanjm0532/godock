package app

import (
	"context"
	"log"
	"slices"

	"github.com/alanjm0532/godock/internal/app/access"
	pluginapi "github.com/alanjm0532/godock/internal/app/entity"
	"github.com/alanjm0532/godock/internal/constants"
	"github.com/alanjm0532/godock/internal/storage"
	appstyle "github.com/alanjm0532/godock/internal/style"
	"github.com/alanjm0532/godock/internal/util"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// App is the search host window. Individual capabilities are supplied
// by plugins registered during construction.
type App struct {
	panel    *mygo.Window
	tray     *mygo.Tray
	shortcut *ui.Signal[string]

	registry    *Registry
	coordinator *Coordinator
	settings    *settingsState
	store       *storage.Store
	settingsWin *mygo.Window
	permissions access.Permissions
	searchOpen  *ui.Signal[bool]
	query       *ui.Signal[string]
	results     *ui.Signal[[]pluginapi.Result]
	resultQuery string
	chosen      *ui.Signal[string]
	inlineView  *ui.Signal[*inlineResultView]
	list        *ui.ListElement[pluginapi.Result, string]
	icons       map[string]*ui.Bitmap
	hide        func()
	iconOf      func(pluginapi.Icon) *ui.Bitmap
}

// New creates the search host with the supplied entity registry.
func New(registry *Registry) *App {
	l := &App{
		registry:   registry,
		shortcut:   ui.NewSignal(""),
		searchOpen: ui.NewSignal(false),
		query:      ui.NewSignal(""),
		results:    ui.NewSignalFunc[[]pluginapi.Result](nil, nil),
		chosen:     ui.NewSignal(""),
		inlineView: ui.NewSignal[*inlineResultView](nil),
		icons:      map[string]*ui.Bitmap{},
	}
	l.hide = func() {
		l.searchOpen.Set(false)
		l.inlineView.Set(nil)
		l.panel.Hide()
	}
	l.iconOf = l.icon
	return l
}

// Show displays the launcher panel on the display containing the pointer.
func (l *App) Show() {
	d := mygo.Screen.DisplayNearestPoint(mygo.Screen.CursorScreenPoint())
	w, h := l.panel.Size()
	l.panel.SetPosition(d.WorkArea.X+(d.WorkArea.Width-w)/2, d.WorkArea.Y+(d.WorkArea.Height-h)/3)
	if l.query.Peek() == "" {
		l.coordinator.Search("")
	} else {
		l.query.Set("")
	}
	l.panel.Show()
	l.panel.Focus()
}

func (l *App) toggle() {
	if l.panel.IsVisible() {
		l.hide()
	} else {
		l.Show()
	}
}

// Ready creates the window, registers system integrations and optionally
// shows the launcher when the application was started by the user.
func (l *App) Ready() {
	util.InitializeDefaultBrowser()
	l.openStore()
	l.loadSettings()
	l.permissions.Initialize(l.refreshSearchPlugins)
	l.coordinator = NewCoordinator(l.searchPlugins(), l.settings.pluginKeywords, l.applyResults)
	l.panel = mygo.NewWindow(mygo.WindowOptions{
		Title:           constants.WindowTitle,
		Panel:           true,
		Hidden:          true,
		Frameless:       true,
		Transparent:     true,
		BackgroundColor: appstyle.WindowBackground,
		Vibrancy:        mygo.VibrancyGlass,
		CornerRadius:    appstyle.PanelCornerRadius,
		Width:           appstyle.PanelWidth,
		Height:          appstyle.PanelHeight,
		DisableResize:   true,
		Content:         appstyle.View(l.view),
	})
	l.panel.OnClose(func(e *mygo.CloseEvent) {
		if e.Quitting {
			return
		}
		e.PreventDefault()
		l.hide()
	})
	l.panel.OnBlur(l.hide)
	l.panel.OnFocus(func() { l.searchOpen.Set(true) })
	mygo.App.OnWillQuit(func(*mygo.QuitEvent) {
		l.stopPluginSettingsTimers()
		l.coordinator.Close()
		for _, p := range l.registry.Plugins() {
			if closer, ok := p.(interface{ Close() }); ok {
				closer.Close()
			}
		}
		if err := l.store.Close(); err != nil {
			log.Printf("close settings database: %v", err)
		}
	})
	mygo.App.OnLocaleChanged(func(string) { l.refreshSearchPlugins() })

	l.registerInitialShortcut()
	l.startPluginSettingsTimers()
	l.setUpTray()
	if !mygo.App.WasOpenedAtLogin() {
		l.Show()
	}
}

func (l *App) startPluginSettingsTimers() {
	for _, p := range l.registry.Plugins() {
		timer, ok := p.(pluginapi.SettingsTimer)
		if !ok {
			continue
		}
		plugin := p
		timer.StartSettingsTimer(func() { l.savePluginSettings(plugin) })
	}
}

func (l *App) stopPluginSettingsTimers() {
	for _, p := range l.registry.Plugins() {
		timer, ok := p.(pluginapi.SettingsTimer)
		if !ok {
			continue
		}
		timer.StopSettingsTimer()
	}
}

func (l *App) applyResults(query string, results []pluginapi.Result) {
	update := func() {
		chosen := l.chosen.Peek()
		keepSelection := l.resultQuery == query && slices.ContainsFunc(results, func(result pluginapi.Result) bool {
			return resultKey(result) == chosen
		})
		l.resultQuery = query
		l.results.Set(results)
		if len(results) == 0 {
			l.chosen.Set("")
		} else if !keepSelection {
			l.chosen.Set(resultKey(results[0]))
			if l.list != nil {
				l.list.ScrollTo(0, 0)
			}
		}
	}
	if l.panel == nil {
		update()
		return
	}
	l.panel.Update(update)
}

func resultKey(result pluginapi.Result) string {
	return result.PluginID + ":" + result.UniqueKey
}

func (l *App) move(by int) {
	results := l.results.Peek()
	if len(results) == 0 {
		return
	}
	i := l.selectedResultIndex(results)
	i = max(0, min(i+by, len(results)-1))
	l.chosen.Set(resultKey(results[i]))
	l.list.ScrollTo(i, 0)
}

func (l *App) selectedResultIndex(results []pluginapi.Result) int {
	chosen := l.chosen.Peek()
	return slices.IndexFunc(results, func(result pluginapi.Result) bool { return resultKey(result) == chosen })
}

// open executes the selected result's primary action and hides the panel.
func (l *App) open() {
	results := l.results.Peek()
	i := l.selectedResultIndex(results)
	if i < 0 {
		return
	}
	result := results[i]
	if !result.Executable {
		return
	}
	l.hide()
	if shortcut, ok := pluginapi.PayloadAs[pluginShortcut](result); ok {
		if opener, opensWindow := shortcut.plugin.(pluginapi.WindowOpener); opensWindow {
			opener.OpenWindow()
		} else {
			l.settings.selected.Set("plugins")
			l.OpenSettings()
		}
		return
	}
	if err := l.registry.Execute(context.Background(), pluginapi.ExecuteRequest{Result: result}); err != nil {
		log.Printf("execute %s result %s: %v", result.PluginID, result.Display.Title, err)
	}
}
