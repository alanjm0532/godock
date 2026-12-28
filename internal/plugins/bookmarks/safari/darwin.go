//go:build darwin

package safari

import (
	"github.com/alanjm0532/godock/internal/plugins/bookmarks/model"
	"github.com/alanjm0532/godock/internal/plugins/bookmarks/platform"
)

func Load() []model.Bookmark {
	path := platform.SafariBookmarksPath()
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
