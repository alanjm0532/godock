package safari

import (
	"os"

	"github.com/alanjm0532/godock/internal/plugins/bookmarks/platform"
)

func Discover() []string {
	path := platform.SafariBookmarksPath()
	if _, err := os.Stat(path); err != nil {
		return nil
	}
	return []string{path}
}
