//go:build darwin

package access

import (
	"errors"
	"log"
	"os"
	"strings"

	"github.com/alanjm0532/godock/internal/plugins/bookmarks/platform"
	appstyle "github.com/alanjm0532/godock/internal/style"
	"github.com/alanjm0532/godock/internal/util"
	"github.com/alanjm0532/godock/locales"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

type Permissions struct {
	blocked *ui.Signal[string]
}

func (p *Permissions) Initialize(window *mygo.Window, refreshSearch, showStartupPermission func()) {
	// Keep searches away from protected files until the first check completes.
	pending := []string{platform.SafariBookmarksPath()}
	for _, root := range platform.ChromiumRoots() {
		pending = append(pending, root.Path)
	}
	util.SetDeniedPaths(pending)
	p.blocked = ui.NewSignal("")
	checked := false
	checking := false
	check := func() {
		if checking {
			return
		}
		checking = true
		go func() {
			denied, names := checkFileAccess()
			window.Update(func() {
				checking = false
				firstCheck := !checked
				checked = true
				p.blocked.Set(names)
				if util.SetDeniedPaths(denied) {
					refreshSearch()
				}
				// A login launch stays in the background until settings are opened.
				if firstCheck && names != "" && !mygo.App.WasOpenedAtLogin() {
					showStartupPermission()
				}
			})
		}()
	}
	check()
	mygo.App.OnDidBecomeActive(func() {
		if p.blocked.Peek() != "" {
			check()
		}
	})
}

func (p *Permissions) Settings() {
	ui.Show(func() bool { return p.blocked.Get() != "" }, func() {
		ui.Row().Style(appstyle.SettingsItemRow).Children(func() {
			ui.Column().Style(appstyle.SettingsRowText).Children(func() {
				ui.Text(locales.Catalog.Say("fileAccess", nil)).Style(appstyle.SettingsLabel)
				ui.Text(func() string {
					return locales.Catalog.Say("fileAccessDenied", nil) + " · " + p.blocked.Get()
				}).Style(appstyle.SettingsDescription)
			})
			ui.Button(locales.Catalog.Say("openFullDiskAccess", nil)).Style(appstyle.SettingsActionButton).OnClick(openFileAccessSettings)
		})
	})
}

func (p *Permissions) Dialog(needsFileAccess func() bool) {
	open := ui.NewSignal(false)
	// Dismissing the dialog keeps it closed until the need for access changes.
	ui.Watch(func() bool {
		return needsFileAccess() && p.blocked.Get() != ""
	}, func(required, _ bool) {
		open.Set(required)
	})
	ui.Dialog(open, func(panel ui.Element) {
		title := locales.Catalog.Say("fileAccessDenied", nil)
		panel.Label(title)
		ui.Text(title).Style(appstyle.SettingsPermissionTitle)
		ui.Text(func() string {
			return locales.Catalog.Say("fileAccessAffected", nil) + " " + p.blocked.Get()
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
	safariPath := platform.SafariBookmarksPath()
	if accessDenied(safariPath) {
		denied = append(denied, safariPath)
		names = append(names, "Safari")
	}
	for _, root := range platform.ChromiumRoots() {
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

func deniedBookmarkPaths(root platform.BrowserRoot) []string {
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
