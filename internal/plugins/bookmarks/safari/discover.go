package safari

import (
	"os"

	"github.com/alanjm0532/godock/internal/plugins/bookmarks/platform"
)

type Source struct {
	Path     string
	IconPath string
}

func Discover() []Source {
	path := platform.SafariBookmarksPath()
	if _, err := os.Stat(path); err != nil {
		return nil
	}
	return []Source{{Path: path, IconPath: platform.BrowserIconPath("Safari")}}
}
