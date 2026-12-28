//go:build !windows && !darwin && !linux

package platform

func ChromiumRoots() []BrowserRoot { return nil }
