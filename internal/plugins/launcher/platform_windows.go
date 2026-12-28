//go:build windows

package launcher

import (
	"strings"

	launcherLocales "github.com/alanjm0532/godock/internal/plugins/launcher/locales"
	"github.com/egoist/mygo"
)

func where(app mygo.InstalledApp) string {
	if i := strings.LastIndex(app.ID, `\`); i >= 0 {
		return app.ID[i+1:]
	}
	return launcherLocales.ApplicationLocation()
}
