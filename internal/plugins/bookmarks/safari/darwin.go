//go:build darwin

package safari

import (
	"github.com/alanjm0532/godock/internal/plugins/bookmarks/model"
	"github.com/alanjm0532/godock/internal/plugins/bookmarks/platform"
	"github.com/alanjm0532/godock/internal/util"
)

func Load(access *util.FileAccess) []model.Bookmark {
	path := platform.SafariBookmarksPath()
	if access.Denied(path) {
		return nil
	}
	bookmarks, err := ParseFile(path)
	if err != nil {
		return nil
	}
	if len(bookmarks) > 0 {
		return bookmarks
	}

	// Fall back to Safari's bundled bookmarks when the user list is empty.
	builtInPath := platform.SafariBuiltInBookmarksPath()
	if builtInPath == "" {
		return nil
	}
	builtIns, builtInErr := ParseFile(builtInPath)
	if builtInErr != nil {
		return nil
	}
	return builtIns
}
