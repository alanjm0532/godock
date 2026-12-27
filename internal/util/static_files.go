package util

import (
	"errors"
	"io/fs"
	"net/http"
	"net/url"
	"path"
	"path/filepath"
	"strings"
)

// ServeStatic serves a URL path from a direct child directory. Missing
// extensionless paths use the directory's index page.
func (files *PluginFiles) ServeStatic(w http.ResponseWriter, request *http.Request, directory, relative string) {
	child, err := files.OpenSubdir(directory)
	if err != nil {
		http.NotFound(w, request)
		return
	}
	defer func() { _ = child.Close() }()

	if relative == "/index.html" {
		relative = "/"
	}
	if relative != "/" && path.Ext(relative) == "" {
		name, pathErr := filepath.Localize(strings.TrimPrefix(relative, "/"))
		if pathErr != nil {
			http.NotFound(w, request)
			return
		}
		if _, statErr := child.root.Stat(name); errors.Is(statErr, fs.ErrNotExist) {
			relative = "/"
		}
	}
	clone := request.Clone(request.Context())
	clone.URL = &url.URL{Path: relative, RawQuery: request.URL.RawQuery}
	http.FileServerFS(child.root.FS()).ServeHTTP(w, clone)
}
