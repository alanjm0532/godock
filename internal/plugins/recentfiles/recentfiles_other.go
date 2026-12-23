//go:build !linux

package recentfiles

func loadRecentFiles() []recentFile { return nil }
