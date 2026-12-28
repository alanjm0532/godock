package util

import "sync/atomic"

var fileAccess atomic.Bool

func init() {
	// macOS searches wait for the first successful permission check.
	fileAccess.Store(!IsDarwin())
}

func CurrentFileAccess() bool {
	return fileAccess.Load()
}

func SetFileAccess(granted bool) bool {
	return fileAccess.Swap(granted) != granted
}
