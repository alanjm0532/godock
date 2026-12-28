package util

import (
	"strings"

	"github.com/egoist/mygo"
)

type Browser uint8

const (
	BrowserUnknown  Browser = 0
	BrowserChrome   Browser = 1
	BrowserChromium Browser = 2
	BrowserEdge     Browser = 3
	BrowserSafari   Browser = 4
)

var DefaultBrowser Browser

func InitializeDefaultBrowser() {
	DefaultBrowser = defaultBrowserName()
}

func defaultBrowserName() Browser {
	app, err := mygo.Shell.DefaultApp("https://example.com")
	if err != nil {
		return BrowserUnknown
	}
	identity := strings.ToLower(app.Name + " " + app.ID + " " + app.Path)
	switch {
	case strings.Contains(identity, "microsoft edge"), strings.Contains(identity, "microsoft-edge"), strings.Contains(identity, "msedge"):
		return BrowserEdge
	case strings.Contains(identity, "chromium"):
		return BrowserChromium
	case strings.Contains(identity, "google chrome"), strings.Contains(identity, "chrome"):
		return BrowserChrome
	case strings.Contains(identity, "safari"):
		return BrowserSafari
	default:
		return BrowserUnknown
	}
}
