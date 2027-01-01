// Package filesearch searches local files with the fd command.
package filesearch

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/alanjm0532/godock/internal/app/entity"
	"github.com/alanjm0532/godock/internal/constants"
	filesearchLocales "github.com/alanjm0532/godock/locales"
	"github.com/egoist/mygo"
	"github.com/kballard/go-shellquote"
)

const (
	searchKeyword = "fd"
	maxResults    = 10
)

type filePayload struct {
	Path string
}

type FileSearch struct{}

func New() *FileSearch {
	return &FileSearch{}
}

func (p *FileSearch) Manifest() entity.Manifest {
	return entity.Manifest{
		ID:                 constants.FileSearchPluginID,
		Name:               filesearchLocales.FilesearchName(),
		Description:        filesearchLocales.FilesearchDescription(),
		Priority:           constants.FileSearchPriority,
		SearchByKeyword:    false,
		SupportsTabPress:   true,
		RequiresFileAccess: true,
	}
}

func (p *FileSearch) Search(ctx context.Context, request entity.SearchRequest) []entity.Result {
	pattern, root, ok := parseQuery(request.Query)
	if !ok {
		return nil
	}
	paths, err := search(ctx, pattern, root, resultLimit(request.Limit))
	if err != nil {
		if ctx.Err() == nil {
			log.Printf("file search: %v", err)
		}
		return nil
	}
	results := make([]entity.Result, 0, len(paths))
	for index, path := range paths {
		results = append(results, entity.Result{
			ID:         path,
			UniqueKey:  path,
			PluginID:   constants.FileSearchPluginID,
			Display:    entity.Display{Title: filepath.Base(path), Subtitle: path, Icon: entity.SystemIcon(path)},
			Index:      index,
			Executable: true,
			Payload:    filePayload{Path: path},
		})
	}
	return results
}

func (p *FileSearch) OnTabPress(request entity.TabPressRequest) entity.TabPressResponse {
	payload, ok := entity.PayloadAs[filePayload](request.Result)
	if !ok {
		return entity.TabPressResponse{}
	}
	path := filepath.Clean(payload.Path)
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		return entity.TabPressResponse{}
	}
	directory := filepath.Dir(path)
	return entity.TabPressResponse{
		Action:     entity.TabPressCustomAction,
		HideWindow: true,
		Run:        func() error { return mygo.Shell.OpenPath(directory) },
	}
}

func (p *FileSearch) Execute(ctx context.Context, request entity.ExecuteRequest) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	payload, ok := entity.PayloadAs[filePayload](request.Result)
	if !ok {
		return fmt.Errorf("file search result has invalid payload")
	}
	return mygo.Shell.OpenPath(payload.Path)
}

func parseQuery(query string) (string, string, bool) {
	if !strings.HasPrefix(strings.ToLower(query), searchKeyword) {
		return "", "", false
	}
	if len(query) == len(searchKeyword) {
		return "", "", false
	}
	if query[len(searchKeyword)] != ' ' && query[len(searchKeyword)] != '\t' {
		return "", "", false
	}
	parts, err := shellquote.Split(strings.TrimSpace(query[len(searchKeyword):]))
	if err != nil {
		return "", "", false
	}
	if len(parts) == 0 {
		return "", "", false
	}
	pattern := parts[0]
	root, err := searchRoot(parts[1:])
	if err != nil {
		return "", "", false
	}
	return pattern, root, true
}

func searchRoot(parts []string) (string, error) {
	if len(parts) == 0 {
		return mygo.App.Path(mygo.PathHome)
	}
	root := parts[0]
	if root == "~" {
		return mygo.App.Path(mygo.PathHome)
	}
	if strings.HasPrefix(root, "~/") {
		home, err := mygo.App.Path(mygo.PathHome)
		if err != nil {
			return "", err
		}
		return filepath.Join(home, strings.TrimPrefix(root, "~/")), nil
	}
	if filepath.IsAbs(root) {
		return root, nil
	}
	home, err := mygo.App.Path(mygo.PathHome)
	if err != nil {
		return "", err
	}
	return filepath.Join(home, root), nil
}

func resultLimit(requestLimit int) int {
	if requestLimit > 0 && requestLimit < maxResults {
		return requestLimit
	}
	return maxResults
}

func search(ctx context.Context, pattern, root string, limit int) ([]string, error) {
	executable, err := fdExecutable()
	if err != nil {
		return nil, err
	}
	args := []string{"--color", "never", "--print0", "--max-results", fmt.Sprint(limit), "--", pattern, root}
	command := exec.CommandContext(ctx, executable, args...) // #nosec G204 -- executable is resolved from the app's packaged resources.
	command.SysProcAttr = fdProcAttr()
	stdout, err := command.StdoutPipe()
	if err != nil {
		return nil, err
	}
	command.Stderr = io.Discard
	startErr := command.Start()
	if startErr != nil {
		return nil, startErr
	}
	paths, readErr := readPaths(stdout, limit)
	waitErr := command.Wait()
	if readErr != nil {
		return nil, readErr
	}
	if waitErr != nil {
		return nil, waitErr
	}
	return paths, nil
}

func readPaths(reader io.Reader, limit int) ([]string, error) {
	paths := make([]string, 0, limit)
	scanner := bufio.NewScanner(reader)
	scanner.Split(scanNull)
	scanner.Buffer(make([]byte, 64*1024), 1024*1024)
	for scanner.Scan() {
		paths = append(paths, scanner.Text())
		if len(paths) >= limit {
			break
		}
	}
	return paths, scanner.Err()
}

func scanNull(data []byte, atEOF bool) (advance int, token []byte, err error) {
	for index, value := range data {
		if value == 0 {
			return index + 1, data[:index], nil
		}
	}
	if atEOF && len(data) > 0 {
		return len(data), data, nil
	}
	return 0, nil, nil
}

func fdExecutable() (string, error) {
	name := "fd"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	if mygo.IsDev() {
		workingDirectory, err := os.Getwd()
		if err != nil {
			return "", fmt.Errorf("find development directory: %w", err)
		}
		path := filepath.Join(workingDirectory, "resources", runtime.GOOS+"-"+runtime.GOARCH, "bin", name)
		return existingFD(path)
	}
	resources, err := mygo.App.Path(mygo.PathResources)
	if err != nil {
		return "", fmt.Errorf("find fd resources: %w", err)
	}
	return existingFD(filepath.Join(resources, "bin", name))
}

func existingFD(path string) (string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return "", fmt.Errorf("fd binary is missing at %s: %w", path, err)
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("fd binary is not a regular file: %s", path)
	}
	return path, nil
}
