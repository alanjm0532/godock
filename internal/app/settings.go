package app

import (
	"log"

	"github.com/alanjm0532/godock/internal/constants"
	appstyle "github.com/alanjm0532/godock/internal/style"
	"github.com/alanjm0532/godock/locales"
	pluginapi "github.com/alanjm0532/godock/pkg/plugin"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

type settingsState struct {
	selected     *ui.Signal[string]
	openAtLogin  *ui.Signal[bool]
	shortcut     *ui.Signal[ui.KeyShortcut]
	pluginEnable map[string]*ui.Signal[bool]
}

func (l *App) loadSettings() {
	shortcut, err := ui.ParseKeyShortcut(constants.ToggleShortcut)
	if err != nil {
		log.Printf("parse default shortcut: %v", err)
	}
	l.settings = &settingsState{
		selected:     ui.NewSignal("general"),
		openAtLogin:  ui.NewSignal(mygo.App.OpenAtLogin()),
		shortcut:     ui.NewSignal(shortcut),
		pluginEnable: map[string]*ui.Signal[bool]{},
	}
	for _, p := range l.registry.Plugins() {
		manifest := p.Manifest()
		l.settings.pluginEnable[manifest.ID] = ui.NewSignal(manifest.Enabled)
	}
}

func (l *App) registerInitialShortcut() {
	requested := l.settings.shortcut.Peek().Accelerator()
	candidates := []string{requested}
	if requested == constants.ToggleShortcut {
		candidates = append(candidates, constants.ToggleShortcutFallback)
	}
	for _, cut := range candidates {
		if cut == "" {
			continue
		}
		if err := mygo.GlobalShortcut.Register(cut, l.toggle); err == nil {
			l.shortcut = cut
			if cut != requested {
				if fallback, parseErr := ui.ParseKeyShortcut(cut); parseErr == nil {
					l.settings.shortcut.Set(fallback)
				}
			}
			return
		} else {
			log.Printf("shortcut %s: %v", cut, err)
		}
	}
}

func (l *App) updateShortcut() {
	requested := l.settings.shortcut.Peek().Accelerator()
	if requested == l.shortcut {
		return
	}
	previous := l.shortcut
	if previous != "" {
		mygo.GlobalShortcut.Unregister(previous)
	}
	if requested != "" {
		if err := mygo.GlobalShortcut.Register(requested, l.toggle); err != nil {
			log.Printf("shortcut %s: %v", requested, err)
			if previous != "" {
				if restoreErr := mygo.GlobalShortcut.Register(previous, l.toggle); restoreErr != nil {
					log.Printf("restore shortcut %s: %v", previous, restoreErr)
				}
			}
			if restored, parseErr := ui.ParseKeyShortcut(previous); parseErr == nil {
				l.settings.shortcut.Set(restored)
			}
			return
		}
	}
	l.shortcut = requested
	l.setTrayMenu()
}

// OpenSettings shows the settings window opened from the tray menu.
func (l *App) OpenSettings() {
	if l.settingsWin == nil {
		l.settingsWin = mygo.NewWindow(mygo.WindowOptions{
			Title:         locales.Settings(),
			Width:         appstyle.SettingsWindowWidth,
			Height:        appstyle.SettingsWindowHeight,
			DisableResize: false,
			Content:       ui.View(l.settingsView),
		})
		l.settingsWin.OnClose(func(e *mygo.CloseEvent) {
			if e.Quitting {
				return
			}
			e.PreventDefault()
			l.settingsWin.Hide()
		})
	}
	l.settingsWin.Show()
}

func (l *App) settingsView() {
	ui.Row().Style(appstyle.SettingsPage).Children(func() {
		ui.Column().Style(appstyle.SettingsSidebar).Children(func() {
			ui.Text(locales.Settings()).Style(appstyle.SettingsSidebarTitle)
			ui.Sidebar(l.settings.selected, func() {
				ui.SidebarItem("general", nil, locales.GeneralSettings())
				ui.SidebarItem("plugins", nil, locales.Plugins())
			}).Label(locales.Settings()).Style(appstyle.SettingsSidebarList)
		})
		ui.Column().Style(appstyle.SettingsContent).Children(func() {
			ui.Dynamic(func() {
				switch l.settings.selected.Get() {
				case "plugins":
					l.pluginsSettings()
				default:
					l.generalSettings()
				}
			})
		})
	})
}

func (l *App) generalSettings() {
	ui.Text(locales.GeneralSettings()).Style(appstyle.SettingsTitle)
	ui.Text(locales.GeneralSettingsDescription()).Style(appstyle.SettingsSubtitle)
	ui.Column().Style(appstyle.SettingsGroup).Children(func() {
		ui.Row().Style(appstyle.SettingsRow).Children(func() {
			ui.Column().Style(appstyle.SettingsRowText).Children(func() {
				ui.Text(locales.OpenAtLogin()).Style(appstyle.SettingsLabel)
				ui.Text(locales.OpenAtLoginDescription()).Style(appstyle.SettingsDescription)
			})
			ui.Switch(l.settings.openAtLogin, "").OnChange(func() {
				if err := mygo.App.SetOpenAtLogin(l.settings.openAtLogin.Peek()); err != nil {
					log.Printf("set open at login: %v", err)
					l.settings.openAtLogin.Set(mygo.App.OpenAtLogin())
				}
				l.setTrayMenu()
			})
		})
		ui.Divider()
		ui.Row().Style(appstyle.SettingsRow).Children(func() {
			ui.Column().Style(appstyle.SettingsRowText).Children(func() {
				ui.Text(locales.ActivationShortcut()).Style(appstyle.SettingsLabel)
				ui.Text(locales.ActivationShortcutDescription()).Style(appstyle.SettingsDescription)
			})
			ui.ShortcutRecorder(l.settings.shortcut).Placeholder(locales.RecordShortcut()).Label(locales.ActivationShortcut()).OnChange(l.updateShortcut)
		})
	})
}

func (l *App) pluginsSettings() {
	ui.Text(locales.Plugins()).Style(appstyle.SettingsTitle)
	ui.Text(locales.PluginsDescription()).Style(appstyle.SettingsSubtitle)
	ui.Column().Style(appstyle.SettingsGroup).Children(func() {
		for _, p := range l.registry.Plugins() {
			l.pluginSettingRow(p)
		}
	})
}

func (l *App) pluginSettingRow(p pluginapi.Plugin) {
	manifest := p.Manifest()
	enabled := l.settings.pluginEnable[manifest.ID]
	ui.Row().Style(appstyle.SettingsRow).Children(func() {
		ui.Column().Style(appstyle.SettingsRowText).Children(func() {
			ui.Text(manifest.Name).Style(appstyle.SettingsLabel)
			ui.Text(locales.PluginVersion(manifest.Version)).Style(appstyle.SettingsDescription)
		})
		ui.Switch(enabled, "").Label(manifest.Name).OnChange(func() {
			l.registry.SetEnabled(manifest.ID, enabled.Peek())
			l.coordinator.SetPlugins(l.registry.EnabledPlugins())
		})
	})
}
