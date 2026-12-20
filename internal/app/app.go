package app

import (
	"context"
	"log"
	"slices"

	"github.com/alanjm0532/godock/internal/constants"
	appstyle "github.com/alanjm0532/godock/internal/style"
	pluginapi "github.com/alanjm0532/godock/pkg/plugin"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

var shortcuts = []string{constants.ToggleShortcut, constants.ToggleShortcutFallback}

// Launcher is the search host window. Individual capabilities are supplied
// by plugins registered during construction.
type Launcher struct {
	panel    *mygo.Window
	tray     *mygo.Tray
	shortcut string

	registry    *Registry
	coordinator *Coordinator
	query       *ui.Signal[string]
	results     *ui.Signal[[]pluginapi.Result]
	loading     *ui.Signal[bool]
	chosen      *ui.Signal[string]
	list        *ui.ListElement[pluginapi.Result, string]
	input       ui.Element
	icons       map[string]*ui.Bitmap
	hide        func()
	iconOf      func(pluginapi.Icon) *ui.Bitmap
}

// equalResults compares the fields rendered by the result list.
func equalResults(a, b []pluginapi.Result) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].ID != b[i].ID || a[i].PluginID != b[i].PluginID || a[i].Title != b[i].Title || a[i].Subtitle != b[i].Subtitle || a[i].Score != b[i].Score || !a[i].Icon.Equal(b[i].Icon) {
			return false
		}
	}
	return true
}

// New creates the search host with the supplied plugin registry.
func New(registry *Registry) *Launcher {
	l := &Launcher{
		registry: registry,
		query:    ui.NewSignal(""),
		results:  ui.NewSignalFunc[[]pluginapi.Result](nil, equalResults),
		loading:  ui.NewSignal(false),
		chosen:   ui.NewSignal(""),
		icons:    map[string]*ui.Bitmap{},
	}
	l.coordinator = NewCoordinator(registry.Plugins(), l.applySnapshot)
	l.hide = func() { l.panel.Hide() }
	l.iconOf = l.icon
	return l
}

// Show displays the launcher panel on the display containing the pointer.
func (l *Launcher) Show() {
	d := mygo.Screen.DisplayNearestPoint(mygo.Screen.CursorScreenPoint())
	w, h := l.panel.Size()
	l.panel.SetPosition(d.WorkArea.X+(d.WorkArea.Width-w)/2, d.WorkArea.Y+(d.WorkArea.Height-h)/3)
	if l.query.Peek() == "" {
		l.coordinator.Search("")
	} else {
		l.query.Set("")
	}
	l.input.Focus()
	l.panel.Show()
}

func (l *Launcher) toggle() {
	if l.panel.IsVisible() {
		l.panel.Hide()
	} else {
		l.Show()
	}
}

// Ready creates the window, registers system integrations and optionally
// shows the launcher when the application was started by the user.
func (l *Launcher) Ready() {
	l.panel = mygo.NewWindow(mygo.WindowOptions{
		Title:         constants.WindowTitle,
		Panel:         true,
		Hidden:        true,
		Frameless:     true,
		Transparent:   true,
		Vibrancy:      mygo.VibrancyGlass,
		CornerRadius:  16,
		Width:         appstyle.PanelWidth,
		Height:        appstyle.PanelHeight,
		DisableResize: true,
		Content:       ui.View(l.view),
	})
	l.panel.OnClose(func(e *mygo.CloseEvent) {
		if e.Quitting {
			return
		}
		e.PreventDefault()
		l.panel.Hide()
	})
	l.panel.OnBlur(l.panel.Hide)
	mygo.App.OnWillQuit(func(*mygo.QuitEvent) { l.coordinator.Close() })
	mygo.App.OnLocaleChanged(func(string) { l.coordinator.Search(l.query.Peek()) })

	for _, cut := range shortcuts {
		if err := mygo.GlobalShortcut.Register(cut, l.toggle); err == nil {
			l.shortcut = cut
			break
		} else {
			log.Printf("shortcut %s: %v", cut, err)
		}
	}
	l.setUpTray()
	if !mygo.App.WasOpenedAtLogin() {
		l.Show()
	}
}

func (l *Launcher) applySnapshot(snapshot Snapshot) {
	update := func() {
		l.results.Set(snapshot.Results)
		l.loading.Set(snapshot.Loading)
	}
	if l.panel == nil {
		update()
		return
	}
	l.panel.Update(update)
}

func resultKey(result pluginapi.Result) string {
	return result.PluginID + ":" + result.ID
}

func (l *Launcher) move(by int) {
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
func (l *Launcher) open() {
	results := l.results.Peek()
	i := slices.IndexFunc(results, func(result pluginapi.Result) bool { return resultKey(result) == l.chosen.Peek() })
	if i < 0 {
		return
	}
	result := results[i]
	actionID := ""
	for _, action := range result.Actions {
		if action.Primary {
			actionID = action.ID
			break
		}
		if actionID == "" {
			actionID = action.ID
		}
	}
	if actionID == "" {
		return
	}
	l.hide()
	if err := l.registry.Execute(context.Background(), pluginapi.ExecuteRequest{Result: result, ActionID: actionID}); err != nil {
		log.Printf("execute %s result %s: %v", result.PluginID, result.Title, err)
	}
}
