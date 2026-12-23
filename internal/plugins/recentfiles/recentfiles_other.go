//go:build !linux && !windows && !darwin

package recentfiles

func loadRecentFiles() []recentFile { return nil }
