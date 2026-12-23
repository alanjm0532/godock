//go:build linux

package recentfiles

import (
	"encoding/xml"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"time"
)

type xbelDocument struct {
	Bookmarks []xbelBookmark `xml:"bookmark"`
	Folders   []xbelFolder   `xml:"folder"`
}

type xbelFolder struct {
	Bookmarks []xbelBookmark `xml:"bookmark"`
	Folders   []xbelFolder   `xml:"folder"`
}

type xbelBookmark struct {
	Href     string `xml:"href,attr"`
	Added    string `xml:"added,attr"`
	Modified string `xml:"modified,attr"`
	Visited  string `xml:"visited,attr"`
}

type parsedRecentFile struct {
	recentFile
	visited time.Time
}

func loadRecentFiles() []recentFile {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}
	data, err := os.ReadFile(filepath.Join(home, ".local", "share", "recently-used.xbel")) //nolint:gosec // The path is fixed under the current user's home directory.
	if err != nil {
		return nil
	}
	var document xbelDocument
	if err := xml.Unmarshal(data, &document); err != nil {
		return nil
	}
	entries := make([]parsedRecentFile, 0, len(document.Bookmarks))
	appendBookmarks(&entries, document.Bookmarks)
	for _, folder := range document.Folders {
		appendFolderBookmarks(&entries, folder)
	}
	sort.SliceStable(entries, func(i, j int) bool {
		return entries[i].visited.After(entries[j].visited)
	})
	files := make([]recentFile, 0, recentFileLoadLimit)
	seen := make(map[string]struct{}, recentFileLoadLimit)
	for _, entry := range entries {
		if _, ok := seen[entry.Path]; ok {
			continue
		}
		seen[entry.Path] = struct{}{}
		files = append(files, entry.recentFile)
		if len(files) == recentFileLoadLimit {
			break
		}
	}
	return files
}

func appendFolderBookmarks(entries *[]parsedRecentFile, folder xbelFolder) {
	appendBookmarks(entries, folder.Bookmarks)
	for _, child := range folder.Folders {
		appendFolderBookmarks(entries, child)
	}
}

func appendBookmarks(entries *[]parsedRecentFile, bookmarks []xbelBookmark) {
	for _, bookmark := range bookmarks {
		path := xbelPath(bookmark.Href)
		if path == "" {
			continue
		}
		info, err := os.Stat(path)
		if err != nil || info.IsDir() {
			continue
		}
		visited := parseXBELTime(bookmark.Visited)
		if visited.IsZero() {
			visited = parseXBELTime(bookmark.Modified)
		}
		if visited.IsZero() {
			visited = parseXBELTime(bookmark.Added)
		}
		*entries = append(*entries, parsedRecentFile{recentFile{Path: path, Name: filepath.Base(path)}, visited})
	}
}

func parseXBELTime(value string) time.Time {
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return time.Time{}
	}
	return parsed
}

func xbelPath(href string) string {
	parsed, err := url.Parse(href)
	if err != nil || parsed.Scheme != "file" {
		return ""
	}
	path, err := url.PathUnescape(parsed.Path)
	if err != nil {
		return ""
	}
	if parsed.Host != "" && parsed.Host != "localhost" {
		path = "//" + parsed.Host + path
	}
	return path
}
