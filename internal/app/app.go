package app

import (
	"context"
	"log"
	"slices"

	"github.com/alanjm0532/godock/internal/app/access"
	"github.com/alanjm0532/godock/internal/constants"
	"github.com/alanjm0532/godock/internal/storage"
	appstyle "github.com/alanjm0532/godock/internal/style"
	"github.com/alanjm0532/godock/internal/util"
	pluginapi "github.com/alanjm0532/godock/pkg/plugin"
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
	chosen      *ui.Signal[string]
	list        *ui.ListElement[pluginapi.Result, string]
	icons       map[string]*ui.Bitmap
	hide        func()
	iconOf      func(pluginapi.Icon) *ui.Bitmap
}

// equalResults compares the stable identity of each result.
func equalResults(a, b []pluginapi.Result) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].PluginID != b[i].PluginID || a[i].UniqueKey != b[i].UniqueKey {
			return false
		}
	}
	return true
}

// New creates the search host with the supplied plugin registry.
func New(registry *Registry) *App {
	l := &App{
		registry:   registry,
		shortcut:   ui.NewSignal(""),
		searchOpen: ui.NewSignal(false),
		query:      ui.NewSignal(""),
		results:    ui.NewSignalFunc[[]pluginapi.Result](nil, equalResults),
		chosen:     ui.NewSignal(""),
		icons:      map[string]*ui.Bitmap{},
	}
	l.hide = func() {
		l.searchOpen.Set(false)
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
	l.coordinator = NewCoordinator(l.registry.EnabledPlugins(), l.settings.pluginKeywords, l.applyResults)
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
	l.permissions.Initialize(l.panel, func() {
		l.coordinator.Search(l.query.Peek())
	}, func() {
		for _, p := range l.registry.EnabledPlugins() {
			if p.Manifest().RequiresFileAccess {
				l.OpenSettings()
				return
			}
		}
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

func (l *App) applyResults(results []pluginapi.Result) {
	update := func() {
		l.results.Set(results)
		if len(results) > 0 {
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
	i := slices.IndexFunc(results, func(result pluginapi.Result) bool { return resultKey(result) == l.chosen.Peek() })
	i = max(0, min(i+by, len(results)-1))
	l.chosen.Set(resultKey(results[i]))
	l.list.ScrollTo(i, 0)
}

// open executes the selected result's primary action and hides the panel.
func (l *App) open() {
	results := l.results.Peek()
	i := slices.IndexFunc(results, func(result pluginapi.Result) bool { return resultKey(result) == l.chosen.Peek() })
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
