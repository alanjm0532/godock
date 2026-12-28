package app

import (
	"errors"
	"log"
	"os"
	"strings"

	appstyle "github.com/alanjm0532/godock/internal/style"
	"github.com/alanjm0532/godock/internal/util"
	"github.com/alanjm0532/godock/locales"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func (l *App) initializePermissions() {
	// Keep searches away from protected files until the first check completes.
	pending := []string{util.SafariBookmarksPath()}
	for _, root := range util.ChromiumRoots() {
		pending = append(pending, root.Path)
	}
	util.SetDeniedPaths(pending)
	l.fileAccess = ui.NewSignal(fileAccessStatus{})
	checking := false
	check := func() {
		if checking {
			return
		}
		checking = true
		go func() {
			denied, names := checkFileAccess()
			l.panel.Update(func() {
				checking = false
				firstCheck := !l.fileAccess.Peek().checked
				l.fileAccess.Set(fileAccessStatus{checked: true, blocked: names})
				if util.SetDeniedPaths(denied) {
					l.coordinator.Search(l.query.Peek())
				}
				// A login launch stays in the background until settings are opened.
				if firstCheck && names != "" && !mygo.App.WasOpenedAtLogin() && l.needsFileAccess() {
					l.OpenSettings()
				}
			})
		}()
	}
	check()
	mygo.App.OnDidBecomeActive(func() {
		if l.fileAccess.Peek().blocked != "" {
			check()
		}
	})
}

func (l *App) permissionSettings() {
	ui.Row().Style(appstyle.SettingsItemRow).Children(func() {
		ui.Column().Style(appstyle.SettingsRowText).Children(func() {
			ui.Text(locales.Catalog.Say("fileAccess", nil)).Style(appstyle.SettingsLabel)
			ui.Text(func() string {
				status := l.fileAccess.Get()
				switch {
				case !status.checked:
					return locales.Catalog.Say("fileAccessChecking", nil)
				case status.blocked == "":
					return locales.Catalog.Say("fileAccessAllowed", nil)
				default:
					return locales.Catalog.Say("fileAccessDenied", nil) + " · " + status.blocked
				}
			}).Style(appstyle.SettingsDescription)
		})
		ui.Show(func() bool { return l.fileAccess.Get().blocked != "" }, func() {
			ui.Button(locales.Catalog.Say("openFullDiskAccess", nil)).Style(appstyle.SettingsActionButton).OnClick(openFileAccessSettings)
		})
	})
}

func (l *App) needsFileAccess() bool {
	for _, p := range l.registry.EnabledPlugins() {
		if p.Manifest().RequiresFileAccess {
			return true
		}
	}
	return false
}

func (l *App) permissionDialog() {
	open := ui.NewSignal(false)
	// Dismissing the dialog keeps it closed until the need for access changes.
	ui.Watch(func() bool {
		for _, p := range l.registry.Plugins() {
			manifest := p.Manifest()
			if manifest.RequiresFileAccess && l.settings.pluginEnable[manifest.ID].Get() {
				return l.fileAccess.Get().blocked != ""
			}
		}
		return false
	}, func(required, _ bool) {
		open.Set(required)
	})
	ui.Dialog(open, func(panel ui.Element) {
		title := locales.Catalog.Say("fileAccessDenied", nil)
		panel.Label(title)
		ui.Text(title).Style(appstyle.SettingsPermissionTitle)
		ui.Text(func() string {
			return locales.Catalog.Say("fileAccessAffected", nil) + " " + l.fileAccess.Get().blocked
		}).Style(appstyle.SettingsLabel)
		ui.Text(locales.Catalog.Say("fileAccessInstructions", nil)).Style(appstyle.SettingsDescription)
		ui.Row().Style(appstyle.SettingsPermissionActions).Children(func() {
			ui.Button(locales.Catalog.Say("fileAccessLater", nil)).OnClick(func() { open.Set(false) })
			ui.PrimaryButton(locales.Catalog.Say("openFullDiskAccess", nil)).OnClick(func() {
				open.Set(false)
				openFileAccessSettings()
			})
		})
	})
}

func openFileAccessSettings() {
	if err := mygo.Shell.OpenExternal("x-apple.systempreferences:com.apple.preference.security?Privacy_AllFiles"); err != nil {
		log.Printf("open macOS Full Disk Access settings: %v", err)
		ui.Current().Toast(err.Error())
	}
}

func checkFileAccess() ([]string, string) {
	var denied []string
	var names []string
	safariPath := util.SafariBookmarksPath()
	if accessDenied(safariPath) {
		denied = append(denied, safariPath)
		names = append(names, "Safari")
	}
	for _, root := range util.ChromiumRoots() {
		restricted := deniedBookmarkPaths(root)
		denied = append(denied, restricted...)
		if len(restricted) == 0 {
			continue
		}
		switch root.Browser {
		case util.BrowserChrome:
			names = append(names, "Chrome")
		case util.BrowserEdge:
			names = append(names, "Edge")
		}
	}
	return denied, strings.Join(names, ", ")
}

func deniedBookmarkPaths(root util.BrowserRoot) []string {
	// Glob skips directories it cannot list.
	_, err := os.ReadDir(root.Path)
	if permissionDenied(err) {
		return []string{root.Path}
	}
	var denied []string
	for _, path := range root.BookmarkPaths() {
		if accessDenied(path) {
			denied = append(denied, path)
		}
	}
	return denied
}

func accessDenied(path string) bool {
	file, err := os.Open(path) // #nosec G304 -- only locally discovered bookmark paths.
	if err != nil {
		return permissionDenied(err)
	}
	_ = file.Close()
	return false
}

func permissionDenied(err error) bool {
	if !errors.Is(err, os.ErrPermission) {
		return false
	}
	log.Printf("macOS file read access denied: %v", err)
	return true
}
