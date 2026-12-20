package launcher

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/alanjm0532/godock/internal/util"
	"github.com/alanjm0532/godock/locales"
	"github.com/egoist/mygo"
)

func where(app mygo.InstalledApp) string {
	if util.IsDarwin() {
		dir := filepath.Dir(app.Path)
		if home, err := os.UserHomeDir(); err == nil && strings.HasPrefix(dir, home) {
			return "~" + dir[len(home):]
		}
		for _, system := range []string{"/System/Applications", "/System/Library/CoreServices/Applications", "/System/Library/CoreServices"} {
			if rest, ok := strings.CutPrefix(dir, system); ok {
				return locales.SystemLocation() + rest
			}
		}
		return strings.TrimPrefix(dir, "/")
	}
	if util.IsWindows() {
		if i := strings.LastIndex(app.ID, `\`); i >= 0 {
			return app.ID[i+1:]
		}
		return locales.ApplicationLocation()
	}
	return strings.TrimSuffix(app.ID, ".desktop")
}
