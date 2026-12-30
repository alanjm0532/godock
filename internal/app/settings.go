package app

import (
	"cmp"
	"context"
	"encoding/json"
	"log"
	"maps"
	"path/filepath"
	"slices"

	"github.com/alanjm0532/godock/internal/constants"
	"github.com/alanjm0532/godock/internal/storage"
	appstyle "github.com/alanjm0532/godock/internal/style"
	"github.com/alanjm0532/godock/internal/util"
	"github.com/alanjm0532/godock/locales"
	pluginapi "github.com/alanjm0532/godock/pkg/plugin"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"
	"github.com/egoist/mygo/ui"
)

type settingsState struct {
	selected       *ui.Signal[string]
	language       *ui.Signal[string]
	theme          *ui.Signal[string]
	openAtLogin    *ui.Signal[bool]
	shortcut       *ui.Signal[ui.KeyShortcut]
	pluginEnable   map[string]*ui.Signal[bool]
	pluginKeywords map[string][]string
}

const (
	mainSettingsKey = "app"
)

type mainSettings struct {
	Theme          mygo.ThemeSource    `json:"theme"`
	OpenAtLogin    bool                `json:"openAtLogin"`
	Shortcut       string              `json:"shortcut"`
	PluginEnable   map[string]bool     `json:"pluginEnable"`
	PluginKeywords map[string][]string `json:"pluginKeywords,omitempty"`
}

func (m *mainSettings) newDefaultSetting() error {
	shortcut, err := ui.ParseKeyShortcut(constants.ToggleShortcut)
	if err != nil {
		return err
	}
	m.OpenAtLogin = false
	m.Shortcut = shortcut.Accelerator()
	m.PluginEnable = make(map[string]bool)
	return nil
}

func (l *App) loadSettings() {
	ctx := context.Background()
	values, err := l.store.LoadAll(ctx)
	if err != nil {
		log.Fatal("load settings: ", err)
	}
	mainSetting := new(mainSettings)
	needSaveMainSetting := false
	if raw, ok := values[mainSettingsKey]; ok {
		if err = json.Unmarshal(raw, mainSetting); err != nil {
			log.Fatal("decode main settings: ", err)
		}
	} else {
		if err = mainSetting.newDefaultSetting(); err != nil {
			log.Fatal("create default settings: ", err)
		}
		needSaveMainSetting = true
	}
	if mainSetting.PluginEnable == nil {
		mainSetting.PluginEnable = make(map[string]bool, len(l.registry.Plugins()))
		needSaveMainSetting = true
	}
	shortcut, err := ui.ParseKeyShortcut(mainSetting.Shortcut)
	if err != nil {
		log.Fatal("parse shortcut: ", err)
	}
	switch mainSetting.Theme {
	case mygo.ThemeSystem, mygo.ThemeLight, mygo.ThemeDark:
	default:
		mainSetting.Theme = mygo.ThemeSystem
	}
	if mainSetting.Theme != mygo.Theme.Source() {
		mygo.Theme.SetSource(mainSetting.Theme)
	}
	l.settings = &settingsState{
		selected:       ui.NewSignal("general"),
		language:       ui.NewSignal(mygo.App.ChosenLocale()),
		theme:          ui.NewSignal(string(mainSetting.Theme)),
		openAtLogin:    ui.NewSignal(mainSetting.OpenAtLogin),
		shortcut:       ui.NewSignal(shortcut),
		pluginEnable:   make(map[string]*ui.Signal[bool], len(l.registry.Plugins())),
		pluginKeywords: make(map[string][]string, len(mainSetting.PluginKeywords)),
	}
	maps.Copy(l.settings.pluginKeywords, mainSetting.PluginKeywords)
	for _, p := range l.registry.Plugins() {
		manifest := p.Manifest()
		enabled, ok := mainSetting.PluginEnable[manifest.ID]
		if !ok {
			enabled = !manifest.DisabledByDefault
			mainSetting.PluginEnable[manifest.ID] = enabled
			needSaveMainSetting = true
		}
		l.registry.SetEnabled(manifest.ID, enabled)
		l.settings.pluginEnable[manifest.ID] = ui.NewSignal(enabled)
	}
	if needSaveMainSetting {
		_ = l.saveMainSettings()
	}
	l.dispatchPluginSettings(values)
}

func (l *App) openStore() {
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		log.Fatal("resolve settings directory: ", err)
	}
	l.store, err = storage.Open(filepath.Join(dir, storage.DatabaseFileName), mygo.IsDev())
	if err != nil {
		log.Fatal("open settings database: ", err)
	}
}

func (l *App) dispatchPluginSettings(values map[string]json.RawMessage) {
	for _, p := range l.registry.Plugins() {
		id := p.Manifest().ID
		if binder, ok := p.(interface{ BindStore(*storage.Store) }); ok {
			binder.BindStore(l.store)
		}
		if writer, ok := p.(pluginapi.SettingsWriter); ok {
			writer.SetSettingsWriter(func(value any) error {
				return l.store.Set(context.Background(), id, value)
			})
		}
		loader, ok := p.(pluginapi.SettingsLoader)
		if !ok {
			continue
		}
		raw, ok := values[id]
		if !ok {
			continue
		}
		if err := loader.LoadSettings(raw); err != nil {
			log.Printf("load settings for plugin %s: %v", id, err)
		}
	}
}

func (l *App) savePluginSettings(p pluginapi.Plugin) {
	saver, ok := p.(pluginapi.SettingsSaver)
	if !ok || l.store == nil {
		return
	}
	value, err := saver.SettingsData()
	if err != nil {
		log.Printf("read settings for plugin %s: %v", p.Manifest().ID, err)
		return
	}
	if err = l.store.Set(context.Background(), p.Manifest().ID, value); err != nil {
		log.Printf("save settings for plugin %s: %v", p.Manifest().ID, err)
	}
}

func (l *App) registerInitialShortcut() {
	requested := l.settings.shortcut.Peek().Accelerator()
	if requested == "" {
		return
	}
	if mygo.GlobalShortcut.IsRegistered(requested) {
		l.shortcut.Set(requested)
		return
	}
	if err := mygo.GlobalShortcut.Register(requested, l.toggle); err != nil {
		log.Printf("shortcut %s: %v", requested, err)
		return
	}
	l.shortcut.Set(requested)
}

func (l *App) updateShortcut() {
	requested := l.settings.shortcut.Peek().Accelerator()
	previous := l.shortcut.Peek()
	if requested == previous {
		return
	}
	if previous != "" {
		mygo.GlobalShortcut.Unregister(previous)
	}
	if requested != "" {
		if err := mygo.GlobalShortcut.Register(requested, l.toggle); err != nil {
			log.Printf("shortcut %s: %v", requested, err)
			if previous != "" {
				if restoreErr := mygo.GlobalShortcut.Register(previous, l.toggle); restoreErr != nil {
					log.Printf("restore shortcut %s: %v", previous, restoreErr)
					l.shortcut.Set("")
					l.setTrayMenu()
				}
			}
			if restored, parseErr := ui.ParseKeyShortcut(previous); parseErr == nil {
				l.settings.shortcut.Set(restored)
			}
			return
		}
	}
	l.shortcut.Set(requested)
	_ = l.saveMainSettings()
	l.setTrayMenu()
}

// OpenSettings shows the settings window.
func (l *App) OpenSettings() {
	if l.settingsWin == nil {
		l.settingsWin = mygo.NewWindow(mygo.WindowOptions{
			Title:           locales.Settings(),
			Width:           appstyle.SettingsWindowWidth,
			Height:          appstyle.SettingsWindowHeight,
			DisableResize:   false,
			BackgroundColor: appstyle.WindowBackground,
			Content:         appstyle.View(l.settingsView),
		})
		l.settingsWin.OnClose(func(e *mygo.CloseEvent) {
			if e.Quitting {
				return
			}
			e.PreventDefault()
			l.permissions.DismissDialog()
			l.settingsWin.Hide()
			l.Show()
		})
	}
	l.settingsWin.Show()
}

func (l *App) settingsView() {
	ui.Row().Style(appstyle.SettingsPage).Children(func() {
		ui.Column().Style(appstyle.SettingsSidebar).Children(func() {
			ui.Text(constants.AppName).Style(appstyle.SettingsSidebarBrand)
			ui.Sidebar(l.settings.selected, func() {
				ui.SidebarItem("general", appstyle.GeneralIcon, locales.GeneralSettings())
				ui.SidebarItem("plugins", appstyle.PluginsIcon, locales.Plugins())
				ui.SidebarItem("keywords", appstyle.SearchIcon, locales.Catalog.Say("searchKeywords", nil))
			}).Label(locales.Settings()).Style(appstyle.SettingsSidebarList)
		})
		ui.Divider()
		ui.Column().Style(appstyle.SettingsContent).Children(func() {
			ui.Dynamic(func() {
				switch l.settings.selected.Get() {
				case "plugins":
					l.pluginsSettings()
				case "keywords":
					l.keywordSettings()
				default:
					l.generalSettings()
				}
			})
		})
	})
	l.permissions.Dialog()
}

func (l *App) generalSettings() {
	c := ui.Current()
	ui.Row().Style(appstyle.SettingsTitleRow).Children(func() {
		ui.Text(locales.GeneralSettings()).Style(appstyle.SettingsTitle)
		ui.Button("").Children(func() {
			ui.Icon(appstyle.GitHubIcon).Style(appstyle.SettingsGitHubIcon)
		}).Style(appstyle.SettingsGitHubButton).Label(locales.Catalog.Say("github", nil)).Tooltip(locales.Catalog.Say("github", nil)).OnClick(func() {
			c.OpenURL(constants.GitHubURL)
		})
	})
	ui.Column().Style(appstyle.SettingsGroup).Children(func() {
		ui.Row().Style(appstyle.SettingsItemRow).Children(func() {
			ui.Column().Style(appstyle.SettingsRowText).Children(func() {
				ui.Text(locales.Language()).Style(appstyle.SettingsLabel)
				ui.Text(locales.LanguageDescription()).Style(appstyle.SettingsDescription)
			})
			ui.SelectNamed(l.settings.language, []string{"", "en", "zh-Hans"}, func(value string) string {
				switch value {
				case "en":
					return locales.LanguageEnglish()
				case "zh-Hans":
					return locales.LanguageChinese()
				default:
					return locales.LanguageSystem()
				}
			}).Label(locales.Language()).Style(appstyle.SettingsSelect)
		})
		ui.Row().Style(appstyle.SettingsItemRow).Children(func() {
			label := locales.Catalog.Say("appearance", nil)
			ui.Column().Style(appstyle.SettingsRowText).Children(func() {
				ui.Text(label).Style(appstyle.SettingsLabel)
			})
			themes := []string{string(mygo.ThemeSystem), string(mygo.ThemeLight), string(mygo.ThemeDark)}
			ui.SelectNamed(l.settings.theme, themes, func(value string) string {
				switch mygo.ThemeSource(value) {
				case mygo.ThemeLight:
					return locales.Catalog.Say("appearanceLight", nil)
				case mygo.ThemeDark:
					return locales.Catalog.Say("appearanceDark", nil)
				default:
					return locales.Catalog.Say("appearanceSystem", nil)
				}
			}).Label(label).Style(appstyle.SettingsSelect)
		})
		ui.Row().Style(appstyle.SettingsItemRow).Children(func() {
			ui.Column().Style(appstyle.SettingsRowText).Children(func() {
				ui.Text(locales.OpenAtLogin()).Style(appstyle.SettingsLabel)
				ui.Text(locales.OpenAtLoginDescription()).Style(appstyle.SettingsDescription)
			})
			ui.Switch(l.settings.openAtLogin, "").OnChange(func() {
				if err := mygo.App.SetOpenAtLogin(l.settings.openAtLogin.Peek()); err != nil {
					log.Printf("set open at login: %v", err)
					l.settings.openAtLogin.Set(mygo.App.OpenAtLogin())
				} else {
					_ = l.saveMainSettings()
				}
				l.setTrayMenu()
			})
		})
		ui.Row().Style(appstyle.SettingsItemRow).Children(func() {
			ui.Column().Style(appstyle.SettingsRowText).Children(func() {
				ui.Text(locales.ActivationShortcut()).Style(appstyle.SettingsLabel)
				ui.Text(locales.ActivationShortcutDescription()).Style(appstyle.SettingsDescription)
			})
			appstyle.SettingsShortcutScope().Children(func() {
				ui.ShortcutRecorder(l.settings.shortcut).Placeholder(locales.RecordShortcut()).Label(locales.ActivationShortcut()).OnChange(l.updateShortcut)
			})
		})
		ui.Row().Style(appstyle.SettingsItemRow).Children(func() {
			ui.Column().Style(appstyle.SettingsRowText).Children(func() {
				ui.Text(locales.CheckForUpdates()).Style(appstyle.SettingsLabel)
				ui.Text(locales.CheckForUpdatesDescription()).Style(appstyle.SettingsDescription)
			})
			ui.Button(locales.CheckForUpdates()).Style(appstyle.SettingsButton).OnClick(updater.CheckForUpdates)
		})
		l.permissions.Settings(func() bool {
			for _, p := range l.registry.Plugins() {
				manifest := p.Manifest()
				if manifest.RequiresFileAccess && l.settings.pluginEnable[manifest.ID].Get() {
					return true
				}
			}
			return false
		})
	})
	ui.Watch(l.settings.language.Get, func(value, _ string) {
		if value == mygo.App.ChosenLocale() {
			return
		}
		mygo.App.SetLocale(value)
	})
	ui.Watch(l.settings.theme.Get, func(value, _ string) {
		source := mygo.ThemeSource(value)
		if source == mygo.Theme.Source() {
			return
		}
		mygo.Theme.SetSource(source)
		_ = l.saveMainSettings()
	})
}

func (l *App) settingsPlugins() []pluginapi.Plugin {
	plugins := l.registry.Plugins()
	slices.SortStableFunc(plugins, func(a, b pluginapi.Plugin) int {
		return cmp.Compare(b.Manifest().SettingsPriority, a.Manifest().SettingsPriority)
	})
	return plugins
}

func (l *App) pluginsSettings() {
	ui.Text(locales.Plugins()).Style(appstyle.SettingsTitle)
	ui.Column().Children(func() {
		previousConfigurable := false
		for i, p := range l.settingsPlugins() {
			view, configurable := p.(pluginapi.SettingsView)
			if i > 0 && (previousConfigurable || configurable) {
				ui.Divider()
			}
			l.pluginSettingRow(p, view)
			previousConfigurable = configurable
		}
	})
}

func (l *App) pluginSettingRow(p pluginapi.Plugin, view pluginapi.SettingsView) {
	manifest := p.Manifest()
	enabled := l.settings.pluginEnable[manifest.ID]
	rowStyle := appstyle.SettingsItemRow
	if view != nil {
		rowStyle = appstyle.SettingsPluginHeaderRow
	}
	ui.Column().Children(func() {
		ui.Row().Style(rowStyle).Children(func() {
			ui.Row().Style(appstyle.SettingsPluginLabelRow).Children(func() {
				ui.Text(manifest.Name).Style(appstyle.SettingsPluginLabel).Tooltip(manifest.Description).Focusable()
				if opener, ok := p.(pluginapi.WindowOpener); ok {
					ui.Button("").Children(func() {
						ui.Icon(appstyle.OpenWindowIcon).Style(appstyle.SettingsOpenWindowIcon)
					}).Style(appstyle.SettingsIconButton).Label(manifest.Name).OnClick(opener.OpenWindow)
				}
			})
			ui.Switch(enabled, "").Style(appstyle.SettingsPluginSwitch).Label(manifest.Name).OnChange(func() {
				requested := enabled.Peek()
				if requested && manifest.RequiresFileAccess && !util.CurrentFileAccess() {
					enabled.Set(false)
					l.permissions.ShowDialog()
					return
				}
				l.registry.SetEnabled(manifest.ID, requested)
				_ = l.saveMainSettings()
				l.refreshSearchPlugins()
			})
		})
		if view == nil {
			return
		}
		ui.Show(func() bool { return enabled.Get() }, func() {
			ui.Column().Style(appstyle.SettingsPluginOptions).Children(func() {
				view.RenderSettings(pluginapi.SettingsContext{
					Save: func() { l.savePluginSettings(p) },
					Refresh: func() {
						if l.coordinator != nil {
							l.coordinator.Search(l.query.Peek())
						}
					},
				})
			})
		})
	})
}

func (l *App) refreshSearchPlugins() {
	l.coordinator.SetPlugins(l.searchPlugins(), l.settings.pluginKeywords)
}

func (l *App) searchPlugins() []pluginapi.Plugin {
	plugins := l.registry.EnabledPlugins()
	if util.CurrentFileAccess() {
		return plugins
	}
	return slices.DeleteFunc(plugins, func(p pluginapi.Plugin) bool {
		return p.Manifest().RequiresFileAccess
	})
}

func (l *App) setPluginKeywords(id string, words []string) error {
	previous := l.settings.pluginKeywords[id]
	l.settings.pluginKeywords[id] = words
	if len(words) == 0 {
		delete(l.settings.pluginKeywords, id)
	}
	if err := l.saveMainSettings(); err != nil {
		l.settings.pluginKeywords[id] = previous
		return err
	}
	l.refreshSearchPlugins()
	return nil
}

func (l *App) saveMainSettings() error {
	if l.store == nil {
		return nil
	}
	main := mainSettings{
		Theme:          mygo.ThemeSource(l.settings.theme.Peek()),
		OpenAtLogin:    l.settings.openAtLogin.Peek(),
		Shortcut:       l.settings.shortcut.Peek().Accelerator(),
		PluginEnable:   make(map[string]bool, len(l.settings.pluginEnable)),
		PluginKeywords: l.settings.pluginKeywords,
	}
	for id, enabled := range l.settings.pluginEnable {
		main.PluginEnable[id] = enabled.Peek()
	}
	if err := l.store.Set(context.Background(), mainSettingsKey, main); err != nil {
		log.Printf("save main settings: %v", err)
		return err
	}
	return nil
}
