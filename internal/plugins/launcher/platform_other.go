//go:build !darwin && !windows

package launcher

import (
	"strings"

	"github.com/egoist/mygo"
)

func where(app mygo.InstalledApp) string {
	return strings.TrimSuffix(app.ID, ".desktop")
}
