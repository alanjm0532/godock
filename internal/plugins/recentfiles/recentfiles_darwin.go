//go:build darwin

package recentfiles

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func loadRecentFiles() []recentFile {
	const script = `ObjC.import('Cocoa')
const urls = $.NSDocumentController.sharedDocumentController.recentDocumentURLs
let paths = []
for (let i = 0; i < urls.count; i++) {
  paths.push(ObjC.unwrap(urls.objectAtIndex(i).path))
}
paths.join('\n')`
	output, err := exec.Command("/usr/bin/osascript", "-l", "JavaScript", "-e", script).Output()
	if err != nil {
		return nil
	}
	files := make([]recentFile, 0, recentFileLoadLimit)
	seen := make(map[string]struct{}, recentFileLoadLimit)
	for _, line := range strings.Split(string(output), "\n") {
		path := strings.TrimSpace(line)
		if path == "" {
			continue
		}
		info, err := os.Stat(path)
		if err != nil || info.IsDir() {
			continue
		}
		path, err = filepath.Abs(path)
		if err != nil {
			continue
		}
		if _, ok := seen[path]; ok {
			continue
		}
		seen[path] = struct{}{}
		files = append(files, recentFile{Path: path, Name: filepath.Base(path)})
		if len(files) == recentFileLoadLimit {
			break
		}
	}
	return files
}
