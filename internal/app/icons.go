package app

import (
	_ "embed"

	"github.com/alanjm0532/godock/internal/style"
	"github.com/alanjm0532/godock/internal/util"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

//go:embed assets/tray-icon-color.png
var trayIconColor []byte

//go:embed assets/tray-icon-template.png
var trayIconTemplate []byte

func (l *Launcher) icon(path string) *ui.Bitmap {
	if path == "" {
		return nil
	}
	if b, ok := l.icons[path]; ok {
		return b
	}
	scale := 1.0
	for _, d := range mygo.Screen.Displays() {
		scale = max(scale, d.ScaleFactor)
	}
	var bitmap *ui.Bitmap
	if data, err := mygo.Shell.FileIcon(path, int(style.IconSize*scale)); err == nil {
		bitmap, _ = ui.DecodeBitmap(data)
	}
	l.icons[path] = bitmap
	return bitmap
}

// trayIcon returns a platform-appropriate magnifying glass image.
func trayIcon() ([]byte, bool) {
	if util.IsDarwin() {
		return trayIconTemplate, true
	}
	return trayIconColor, false
}
