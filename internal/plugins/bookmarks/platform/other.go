//go:build !windows && !darwin && !linux

package platform

func ChromiumRoots() []BrowserRoot { return nil }

func SafariBookmarksPath() string { return "" }

func SafariBuiltInBookmarksPath() string { return "" }
