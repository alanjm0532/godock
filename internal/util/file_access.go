package util

import (
	"maps"
	"path/filepath"
	"sync/atomic"
)

type FileAccess struct {
	denied map[string]bool
}

var fileAccess atomic.Pointer[FileAccess]

func CurrentFileAccess() *FileAccess {
	return fileAccess.Load()
}

func (a *FileAccess) Denied(path string) bool {
	if a == nil {
		return false
	}
	// A directory restriction also applies to its descendants.
	path = filepath.Clean(path)
	for {
		if a.denied[path] {
			return true
		}
		parent := filepath.Dir(path)
		if parent == path {
			return false
		}
		path = parent
	}
}

func SetDeniedPaths(denied []string) bool {
	paths := make(map[string]bool, len(denied))
	for _, path := range denied {
		paths[filepath.Clean(path)] = true
	}
	previous := fileAccess.Load()
	if previous != nil && maps.Equal(previous.denied, paths) {
		return false
	}
	// Publish a new snapshot only when permissions change.
	fileAccess.Store(&FileAccess{denied: paths})
	return true
}
