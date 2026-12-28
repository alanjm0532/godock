//go:build darwin

package platform

import "github.com/alanjm0532/godock/internal/util"

func ChromiumRoots() []BrowserRoot {
	return util.ChromiumRoots()
}

func SafariBookmarksPath() string {
	return util.SafariBookmarksPath()
}
