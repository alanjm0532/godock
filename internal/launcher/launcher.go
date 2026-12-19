package launcher

import (
	"log"
	"slices"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

const (
	width, height = 680, 420
	iconSize      = 28 // DIPs
)

var shortcuts = []string{"Alt+Shift+Space", "CmdOrCtrl+Alt+Shift+Space"}

// Launcher holds the panel state and the actions that connect it to the OS.
type Launcher struct {
	panel    *mygo.Window
	tray     *mygo.Tray
	shortcut string

	apps    *ui.Signal[[]mygo.InstalledApp]
	query   *ui.Signal[string]
	loading *ui.Signal[bool]
	// results are the apps matching the query, best first, and chosen
	// the path of the one Enter opens.
	results *ui.Memo[[]mygo.InstalledApp]
	chosen  *ui.Signal[string]
	list    *ui.ListElement[mygo.InstalledApp, string]
	input   ui.Element
	icons   map[string]*ui.Bitmap // by app path; nil where the app has none
	// launch opens an app, and hide hides the panel: the system's and the
	// window's, but in tests.
	launch func(mygo.InstalledApp) error
	hide   func()
	// icon draws an app's icon, nil for none.
	iconOf func(app mygo.InstalledApp) *ui.Bitmap
}

// New creates a launcher with its state and OS actions initialized.
func New() *Launcher {
	l := &Launcher{
		apps:    ui.NewSignalFunc[[]mygo.InstalledApp](nil, nil),
		query:   ui.NewSignal(""),
		loading: ui.NewSignal(false),
		chosen:  ui.NewSignal(""),
		icons:   map[string]*ui.Bitmap{},
		launch:  mygo.Shell.LaunchApp,
	}
	l.hide = func() { l.panel.Hide() }
	l.iconOf = l.icon
	return l
}

// Show displays the launcher panel on the display containing the pointer.
func (l *Launcher) Show() {
	d := mygo.Screen.DisplayNearestPoint(mygo.Screen.CursorScreenPoint())
	w, h := l.panel.Size()
	l.panel.SetPosition(d.WorkArea.X+(d.WorkArea.Width-w)/2, d.WorkArea.Y+(d.WorkArea.Height-h)/3)
	l.query.Set("")
	l.load()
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
		Title:         "GoDock",
		Panel:         true,
		Hidden:        true,
		Frameless:     true,
		Transparent:   true,
		Vibrancy:      mygo.VibrancyGlass,
		CornerRadius:  16,
		Width:         width,
		Height:        height,
		DisableResize: true,
		Content:       ui.View(l.view),
	})
	// Hide rather than close, on Escape, Cmd-W or Alt-F4, and when the user
	// goes elsewhere: the panel shows again at once, as it was. Quitting
	// destroys it: a panel kept open then would cancel the quit.
	l.panel.OnClose(func(e *mygo.CloseEvent) {
		if e.Quitting {
			return
		}
		e.PreventDefault()
		l.panel.Hide()
	})
	l.panel.OnBlur(l.panel.Hide)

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
		l.Show() // started by the user: show what it does
	}
}

func (l *Launcher) move(by int) {
	results := l.results.Peek()
	if len(results) == 0 {
		return
	}
	i := slices.IndexFunc(results, func(a mygo.InstalledApp) bool { return a.Path == l.chosen.Peek() })
	i = max(0, min(i+by, len(results)-1))
	l.chosen.Set(results[i].Path)
	l.list.ScrollTo(i, 0)
}

// open launches the chosen app and hides the panel, which gives the
// keyboard back to the app the user was in, before the launched app takes it.
func (l *Launcher) open() {
	results := l.results.Peek()
	i := slices.IndexFunc(results, func(a mygo.InstalledApp) bool { return a.Path == l.chosen.Peek() })
	if i < 0 {
		return
	}
	app := results[i]
	l.hide()
	if err := l.launch(app); err != nil {
		log.Printf("launching %s: %v", app.Name, err)
	}
}

// load lists the installed apps on a goroutine, as at each show, where apps
// may have come or gone since.
func (l *Launcher) load() {
	l.loading.Set(true)
	go func() {
		apps, err := mygo.Shell.InstalledApps()
		if err != nil {
			log.Print(err)
		}
		l.panel.Update(func() {
			l.apps.Set(apps)
			l.loading.Set(false)
		})
	}()
}
