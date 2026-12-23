// Package recentfiles provides the recently opened files plugin.
package recentfiles

import (
	"context"
	"fmt"
	"net/url"
	"path/filepath"
	"strings"

	recentFilesLocales "github.com/alanjm0532/godock/internal/plugins/recentfiles/locales"
	"github.com/alanjm0532/godock/pkg/plugin"
	"github.com/egoist/mygo"
)

type recentFile struct {
	Path string
	Name string
}

type recentFilePayload struct {
	Path string
}

const recentFileDisplayLimit = 3
const recentFileLoadLimit = 20

var recentFileIndexes = [...]int{4, 9, 10}

type RecentFiles struct{}

func New() *RecentFiles { return &RecentFiles{} }

func (p *RecentFiles) Manifest() plugin.Manifest {
	return plugin.Manifest{
		ID:               "recent-files",
		Name:             recentFilesLocales.RecentFilesName(),
		Version:          "1.0.0",
		Description:      recentFilesLocales.RecentFilesDescription(),
		Priority:         120,
		SearchEmptyQuery: true,
	}
}

func (p *RecentFiles) Search(ctx context.Context, request plugin.SearchRequest) []plugin.Result {
	if err := ctx.Err(); err != nil {
		return nil
	}
	files := loadRecentFiles()
	query := strings.ToLower(request.Query)
	results := make([]plugin.Result, 0, recentFileDisplayLimit)
	for _, file := range files {
		if query != "" && !strings.Contains(strings.ToLower(file.Name), query) && !strings.Contains(strings.ToLower(file.Path), query) {
			continue
		}
		if query == "" && len(results) == recentFileDisplayLimit {
			break
		}
		index := len(results)
		if query == "" {
			index = recentFileIndexes[index]
		}
		results = append(results, plugin.Result{
			ID:        file.Path,
			UniqueKey: file.Path,
			Display: plugin.Display{
				Title:    file.Name,
				Subtitle: file.Path,
				Icon:     plugin.FileIcon(file.Path),
			},
			Index:      index,
			Executable: true,
			Payload:    recentFilePayload{Path: file.Path},
		})
	}
	if query != "" && len(results) == 0 && len(files) > 0 {
		results = append(results, plugin.Result{
			ID:         files[0].Path,
			UniqueKey:  files[0].Path,
			Display:    plugin.Display{Title: files[0].Name, Subtitle: files[0].Path, Icon: plugin.FileIcon(files[0].Path)},
			Index:      4,
			Executable: true,
			Payload:    recentFilePayload{Path: files[0].Path},
		})
	}
	return results
}

func (p *RecentFiles) Execute(ctx context.Context, request plugin.ExecuteRequest) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	payload, ok := plugin.PayloadAs[recentFilePayload](request.Result)
	if !ok {
		return fmt.Errorf("recent file result has invalid payload")
	}
	return mygo.Shell.OpenExternal((&url.URL{Scheme: "file", Path: filepath.Clean(payload.Path)}).String())
}
