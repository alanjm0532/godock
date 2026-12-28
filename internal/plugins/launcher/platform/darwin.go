//go:build darwin

package platform

import (
	"os"
	"path/filepath"
	"strings"

	launcherLocales "github.com/alanjm0532/godock/internal/plugins/launcher/locales"
	"github.com/egoist/mygo"
)

func Location(app mygo.InstalledApp) string {
	dir := filepath.Dir(app.Path)
	if home, err := os.UserHomeDir(); err == nil && strings.HasPrefix(dir, home) {
		return "~" + dir[len(home):]
	}
	for _, system := range []string{"/System/Applications", "/System/Library/CoreServices/Applications", "/System/Library/CoreServices"} {
		if rest, ok := strings.CutPrefix(dir, system); ok {
			return launcherLocales.SystemLocation() + rest
		}
	}
	return strings.TrimPrefix(dir, "/")
}
