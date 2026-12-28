//go:build !darwin && !windows

package platform

import (
	"strings"

	"github.com/egoist/mygo"
)

func Location(app mygo.InstalledApp) string {
	return strings.TrimSuffix(app.ID, ".desktop")
}
