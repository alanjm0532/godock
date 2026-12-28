package bookmarks

import (
	"errors"
	"log"
	"os"
	"strings"

	"github.com/alanjm0532/godock/internal/plugins/bookmarks/chromium"
	"github.com/alanjm0532/godock/internal/plugins/bookmarks/locales"
	"github.com/alanjm0532/godock/internal/plugins/bookmarks/platform"
	appstyle "github.com/alanjm0532/godock/internal/style"
	"github.com/alanjm0532/godock/internal/util"
	"github.com/alanjm0532/godock/pkg/plugin"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func (p *Bookmarks) renderBookmarkAccess(ctx plugin.SettingsContext) {
	window := ui.Current()
	blocked := ui.NewSignal("")
	checked := false
	checking := false
	disposed := false
	ui.OnCleanup(func() { disposed = true })

	// The settings controls mount when the switch turns on. Check again on return from System Settings.
	ui.Watch(window.WindowActive().Get, func(active, _ bool) {
		if !active || checking {
			return
		}
		checking = true
		go func() {
			browsers := blockedBrowsers()
			window.Post(func() {
				checking = false
				if disposed {
					return
				}
				if checked && blocked.Peek() == browsers {
					return
				}
				checked = true
				blocked.Set(browsers)
				// Discard partial results even if a previous refresh is still running.
				p.mu.Lock()
				p.cache = util.NewRefreshCache[bookmarkSnapshot](bookmarkCacheTTL)
				p.mu.Unlock()
				ctx.Refresh()
			})
		}()
	})

	ui.Show(func() bool { return blocked.Get() != "" }, func() {
		ui.Row().Style(appstyle.SettingsRow).Children(func() {
			ui.Column().Style(appstyle.SettingsRowText).Children(func() {
				ui.Text(func() string {
					return locales.Message("accessDenied") + " · " + blocked.Get()
				}).Style(appstyle.SettingsLabel)
				ui.Text(locales.Message("accessInstructions")).Style(appstyle.SettingsDescription)
			})
			ui.Button(locales.Message("openSettings")).Style(appstyle.SettingsActionButton).OnClick(func() {
				if err := mygo.Shell.OpenExternal("x-apple.systempreferences:com.apple.preference.security?Privacy_AllFiles"); err != nil {
					log.Printf("open macOS Full Disk Access settings: %v", err)
					window.Toast(err.Error())
				}
			})
		})
	})
}

func blockedBrowsers() string {
	var names []string
	// Stat can succeed even when macOS denies opening the file for reading.
	if accessDenied(platform.SafariBookmarksPath()) {
		names = append(names, "Safari")
	}
	denied := make(map[util.Browser]bool)
	for _, root := range platform.ChromiumRoots() {
		// Glob skips directories it cannot list.
		_, err := os.ReadDir(root.Path)
		denied[root.Browser] = permissionDenied(err)
	}
	for _, source := range chromium.Discover() {
		denied[source.Browser] = denied[source.Browser] || accessDenied(source.Path)
	}
	if denied[util.BrowserChrome] {
		names = append(names, "Chrome")
	}
	if denied[util.BrowserEdge] {
		names = append(names, "Edge")
	}
	return strings.Join(names, ", ")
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
	log.Printf("macOS bookmark access denied: %v", err)
	return true
}
