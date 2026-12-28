package safari

import (
	"os"

	"github.com/alanjm0532/godock/internal/plugins/bookmarks/platform"
	"github.com/alanjm0532/godock/internal/util"
)

func Discover(access *util.FileAccess) []string {
	path := platform.SafariBookmarksPath()
	if access.Denied(path) {
		return nil
	}
	if _, err := os.Stat(path); err != nil {
		return nil
	}
	return []string{path}
}

func BuiltInPath() string {
	return platform.SafariBuiltInBookmarksPath()
}
