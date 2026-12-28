package platform

import "github.com/alanjm0532/godock/internal/util"

// BrowserRoot identifies a Chromium profile directory.
type BrowserRoot struct {
	Browser util.Browser
	Path    string
}
