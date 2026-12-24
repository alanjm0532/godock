package app

import (
	_ "embed"
	"os"

	"github.com/alanjm0532/godock/internal/style"
	"github.com/alanjm0532/godock/internal/util"
	"github.com/alanjm0532/godock/pkg/plugin"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

//go:embed assets/tray-icon-color.png
var trayIconColor []byte

//go:embed assets/tray-icon-template.png
var trayIconTemplate []byte

//go:embed assets/window-icon-transparent.png
var windowIconTransparent []byte

func (l *App) icon(source plugin.Icon) *ui.Bitmap {
	if source.Empty() {
		return nil
	}
	key := source.CacheKey()
	if b, ok := l.icons[key]; ok {
		return b
	}
	scale := 1.0
	for _, d := range mygo.Screen.Displays() {
		scale = max(scale, d.ScaleFactor)
	}
	var data []byte
	switch source.Kind {
	case plugin.IconKindSystem:
		data, _ = mygo.Shell.FileIcon(source.Value, int(style.IconSize*scale))
	case plugin.IconKindFile:
		data, _ = os.ReadFile(source.Value)
	case plugin.IconKindData:
		data = source.Data
	}
	var bitmap *ui.Bitmap
	if len(data) > 0 {
		bitmap, _ = ui.DecodeBitmap(data)
	}
	l.icons[key] = bitmap
	return bitmap
}

// trayIcon returns a platform-appropriate GoDock icon.
func trayIcon() ([]byte, bool) {
	if util.IsDarwin() {
		return trayIconTemplate, true
	}
	return trayIconColor, false
}
