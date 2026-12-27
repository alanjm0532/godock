// Package web manages user-uploaded Web plugins.
package web

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image/png"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	weblocales "github.com/alanjm0532/godock/internal/plugins/web/locales"
	appstyle "github.com/alanjm0532/godock/internal/style"
	"github.com/alanjm0532/godock/internal/util"
	"github.com/alanjm0532/godock/pkg/plugin"
	"github.com/egoist/mygo"
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/google/uuid"
	"github.com/sergeymakinen/go-ico"
)

const (
	pluginID            = "webplugins"
	pluginRootName      = "web-plugins"
	windowWidth         = 1100
	windowHeight        = 760
	maxArchiveEntrySize = 256 << 20
)

type storedPlugin struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	URL     string `json:"url,omitempty"`
	Enabled *bool  `json:"enabled,omitempty"`
}

type settings struct {
	Plugins []storedPlugin `json:"plugins"`
}

type webPlugin struct {
	ID        string
	Name      string
	URL       string
	Enabled   bool
	Directory string
	IconPNG   []byte
}

type webPayload struct{ ID string }

type webDraft struct {
	name    *ui.Signal[string]
	enabled *ui.Signal[bool]
}

type searchIndex struct {
	cache   *util.PrefixMatchCache
	plugins []webPlugin
}

type webWindow struct {
	window *mygo.Window
	view   *ui.Signal[*mygo.WebView]
}

// WebPlugins provides uploaded Web bundles as exact-match search results.
type WebPlugins struct {
	mu        sync.RWMutex
	root      string
	plugins   []webPlugin
	signal    *ui.Signal[[]webPlugin]
	index     *searchIndex
	drafts    map[string]*webDraft
	icons     map[string]*ui.Bitmap
	urlDialog *ui.Signal[bool]
	urlDraft  *ui.Signal[string]
	windows   map[string]*webWindow
	server    *http.Server
	baseURL   string
}

func New() *WebPlugins {
	p := &WebPlugins{
		signal:    ui.NewSignalFunc[[]webPlugin](nil, equalPlugins),
		index:     buildSearchIndex(nil),
		drafts:    make(map[string]*webDraft),
		icons:     make(map[string]*ui.Bitmap),
		urlDialog: ui.NewSignal(false),
		urlDraft:  ui.NewSignal(""),
		windows:   make(map[string]*webWindow),
	}
	dataDir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		log.Printf("resolve Web plugin directory: %v", err)
		return p
	}
	p.root = filepath.Join(dataDir, pluginRootName)
	if err = os.MkdirAll(p.root, 0o750); err != nil {
		log.Printf("create Web plugin directory: %v", err)
		return p
	}
	p.startServer()
	return p
}

func (p *WebPlugins) Manifest() plugin.Manifest {
	return plugin.Manifest{
		ID:               pluginID,
		Name:             weblocales.WebPluginsName(),
		Version:          "1.0.0",
		Description:      weblocales.WebPluginsDescription(),
		Priority:         170,
		SettingsPriority: 600,
		SearchEmptyQuery: false,
	}
}

func (p *WebPlugins) Search(ctx context.Context, request plugin.SearchRequest) []plugin.Result {
	query := request.Query
	p.mu.RLock()
	index := p.index
	p.mu.RUnlock()
	if index == nil || len(query) == 0 {
		return nil
	}
	matches := index.cache.Match(query)
	matched := make(map[int]int, len(matches))
	pluginIndexes := make([]int, 0, len(matches))
	for _, candidate := range matches {
		if err := ctx.Err(); err != nil {
			return nil
		}
		matched[candidate.ItemIndex] = candidate.Score
		pluginIndexes = append(pluginIndexes, candidate.ItemIndex)
	}
	slices.Sort(pluginIndexes)
	results := make([]plugin.Result, 0)
	for _, pluginIndex := range pluginIndexes {
		item := index.plugins[pluginIndex]
		results = append(results, plugin.Result{
			ID:         item.ID,
			UniqueKey:  item.ID,
			PluginID:   pluginID,
			Display:    plugin.Display{Mode: plugin.DisplayModeSingleLine, Title: item.Name, Icon: plugin.DataIcon(item.IconPNG)},
			Index:      matched[pluginIndex],
			Executable: true,
			Payload:    webPayload{ID: item.ID},
		})
	}
	return results
}

func buildSearchIndex(plugins []webPlugin) *searchIndex {
	snapshot := append([]webPlugin(nil), plugins...)
	names := make([][]string, len(snapshot))
	for pluginIndex, item := range snapshot {
		if item.Enabled {
			names[pluginIndex] = []string{item.Name}
		}
	}
	index := &searchIndex{
		cache:   util.NewPrefixMatchCache(names),
		plugins: snapshot,
	}
	return index
}

func (p *WebPlugins) Execute(ctx context.Context, request plugin.ExecuteRequest) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	payload, ok := plugin.PayloadAs[webPayload](request.Result)
	if !ok {
		return errors.New("web plugin result has invalid payload")
	}
	return p.openWindow(payload.ID)
}

func (p *WebPlugins) LoadSettings(raw json.RawMessage) error {
	if p.root == "" {
		return errors.New("web plugin directory is unavailable")
	}
	var value settings
	if err := json.Unmarshal(raw, &value); err != nil {
		return err
	}
	loaded := make([]webPlugin, 0, len(value.Plugins))
	for _, item := range value.Plugins {
		if _, err := uuid.Parse(item.ID); err != nil {
			continue
		}
		enabled := true
		if item.Enabled != nil {
			enabled = *item.Enabled
		}
		if item.URL != "" {
			loaded = append(loaded, webPlugin{ID: item.ID, Name: item.Name, URL: item.URL, Enabled: enabled})
			continue
		}
		directory := filepath.Join(p.root, item.ID)
		iconPNG, err := os.ReadFile(filepath.Join(directory, "favicon.png")) // #nosec G304 -- directory comes from a validated UUID under the app data root.
		if err != nil {
			log.Printf("load Web plugin %s icon: %v", item.ID, err)
			continue
		}
		if _, err = os.Stat(filepath.Join(directory, "index.html")); err != nil {
			log.Printf("load Web plugin %s entry: %v", item.ID, err)
			continue
		}
		loaded = append(loaded, webPlugin{
			ID:        item.ID,
			Name:      item.Name,
			Enabled:   enabled,
			Directory: directory,
			IconPNG:   iconPNG,
		})
	}
	p.mu.Lock()
	p.plugins = loaded
	p.index = buildSearchIndex(loaded)
	p.mu.Unlock()
	p.signal.Set(append([]webPlugin(nil), loaded...))
	return nil
}

func (p *WebPlugins) SettingsData() (any, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	items := make([]storedPlugin, 0, len(p.plugins))
	for _, item := range p.plugins {
		enabled := item.Enabled
		items = append(items, storedPlugin{ID: item.ID, Name: item.Name, URL: item.URL, Enabled: &enabled})
	}
	return settings{Plugins: items}, nil
}

func (p *WebPlugins) RenderSettings(ctx plugin.SettingsContext) {
	ui.Row().Style(appstyle.SettingsRow).Children(func() {
		ui.Column().Style(appstyle.SettingsRowText).Children(func() {
			ui.Text(weblocales.WebPluginsSettingsDescription()).Style(appstyle.SettingsDescription)
		})
		ui.Button(weblocales.AddWebPlugin()).Style(appstyle.SettingsActionButton).OnClick(func() {
			p.importPlugin(ctx)
		})
		ui.Button(weblocales.Catalog.Say("addWebLink", nil)).Style(appstyle.SettingsActionButton).OnClick(func() {
			p.urlDraft.Set("")
			p.urlDialog.Set(true)
		})
	})
	ui.Dynamic(func() {
		plugins := p.signal.Get()
		ui.For(plugins, func(item webPlugin) string { return item.ID }, func(item webPlugin) {
			p.pluginRow(item, ctx)
		})
	})
	ui.Dialog(p.urlDialog, func(panel ui.Element) {
		add := func() {
			if err := p.addURLPlugin(p.urlDraft.Peek(), ctx); err != nil {
				ui.Current().Toast(err.Error())
				return
			}
			p.urlDialog.Set(false)
		}
		panel.Label(weblocales.Catalog.Say("webLinkURL", nil)).Style(mygostyle.Gap(12))
		ui.TextInput(p.urlDraft).Placeholder(weblocales.Catalog.Say("webLinkURLPlaceholder", nil)).OnSubmit(add).AutoFocus().Label(weblocales.Catalog.Say("webLinkURL", nil))
		ui.Row().Style(mygostyle.Direction(mygostyle.Horizontal), mygostyle.Justify(mygostyle.End)).Children(func() {
			ui.PrimaryButton(weblocales.Catalog.Say("saveWebLink", nil)).OnClick(add)
		})
	})
}

func (p *WebPlugins) pluginRow(item webPlugin, ctx plugin.SettingsContext) {
	draft := p.draft(item)
	ui.Column().Style(pluginRowStyle).Children(func() {
		ui.Row().Style(pluginSettingsRow).Children(func() {
			if item.URL == "" {
				ui.Image(p.pluginBitmap(item)).Style(pluginIconStyle)
			} else {
				ui.Icon(openPluginIcon).Style(pluginIconStyle)
			}
			ui.EditableText(draft.name).Style(pluginNameStyle)
			ui.Watch(draft.name.Get, func(name, _ string) {
				if name == item.Name {
					return
				}
				p.update(item.ID, name, ctx)
			})
			ui.Row().Style(pluginActionGroup).Children(func() {
				ui.Button("").Label(weblocales.OpenWebPlugin()).Tooltip(weblocales.OpenWebPlugin()).Style(pluginActionButton).Children(func() {
					ui.Icon(openPluginIcon).Style(pluginActionIcon)
				}).OnClick(func() {
					if err := p.openWindow(item.ID); err != nil {
						ui.Current().Toast(err.Error())
					}
				})
				ui.Button("").Label(weblocales.RemoveWebPlugin()).Tooltip(weblocales.RemoveWebPlugin()).Style(pluginActionButton).Children(func() {
					ui.Icon(removePluginIcon).Style(pluginActionIcon)
				}).OnClick(func() {
					p.remove(item.ID, ctx)
				})
			})
			ui.Switch(draft.enabled, "").Style(pluginSwitchStyle).Label(weblocales.PluginEnabled()).OnChange(func() {
				p.setEnabled(item.ID, draft.enabled.Peek(), ctx)
			})
		})
	})
}

func (p *WebPlugins) pluginBitmap(item webPlugin) *ui.Bitmap {
	if bitmap, exists := p.icons[item.ID]; exists {
		return bitmap
	}
	bitmap, _ := ui.DecodeBitmap(item.IconPNG)
	p.icons[item.ID] = bitmap
	return bitmap
}

func (p *WebPlugins) draft(item webPlugin) *webDraft {
	if draft := p.drafts[item.ID]; draft != nil {
		return draft
	}
	draft := &webDraft{name: ui.NewSignal(item.Name), enabled: ui.NewSignal(item.Enabled)}
	p.drafts[item.ID] = draft
	return draft
}

func (p *WebPlugins) update(id, name string, ctx plugin.SettingsContext) {
	p.mu.Lock()
	for index := range p.plugins {
		if p.plugins[index].ID == id {
			p.plugins[index].Name = name
			if current := p.windows[id]; current != nil {
				current.window.SetTitle(name)
			}
			break
		}
	}
	items := append([]webPlugin(nil), p.plugins...)
	p.index = buildSearchIndex(items)
	p.mu.Unlock()
	p.signal.Set(items)
	if ctx.Save != nil {
		ctx.Save()
	}
	if ctx.Refresh != nil {
		ctx.Refresh()
	}
}

func (p *WebPlugins) setEnabled(id string, enabled bool, ctx plugin.SettingsContext) {
	p.mu.Lock()
	for index := range p.plugins {
		if p.plugins[index].ID == id {
			p.plugins[index].Enabled = enabled
			break
		}
	}
	items := append([]webPlugin(nil), p.plugins...)
	p.index = buildSearchIndex(items)
	p.mu.Unlock()
	p.signal.Set(items)
	if ctx.Save != nil {
		ctx.Save()
	}
	if ctx.Refresh != nil {
		ctx.Refresh()
	}
}

func (p *WebPlugins) remove(id string, ctx plugin.SettingsContext) {
	p.mu.Lock()
	filtered := make([]webPlugin, 0, len(p.plugins))
	var directory string
	for _, item := range p.plugins {
		if item.ID == id {
			directory = item.Directory
			continue
		}
		filtered = append(filtered, item)
	}
	p.plugins = filtered
	p.index = buildSearchIndex(filtered)
	if current := p.windows[id]; current != nil {
		current.window.Close()
		delete(p.windows, id)
	}
	p.mu.Unlock()
	delete(p.drafts, id)
	if directory != "" {
		if err := os.RemoveAll(directory); err != nil {
			ui.Current().Toast(err.Error())
		}
	}
	p.signal.Set(append([]webPlugin(nil), filtered...))
	if ctx.Save != nil {
		ctx.Save()
	}
	if ctx.Refresh != nil {
		ctx.Refresh()
	}
}

func (p *WebPlugins) importPlugin(ctx plugin.SettingsContext) {
	current := ui.Current()
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Title:   weblocales.ChooseWebPlugin(),
			Filters: []mygo.FileFilter{{Name: weblocales.WebPluginArchive(), Extensions: []string{"zip", "tar"}}},
		})
		if err != nil {
			current.Post(func() { current.Toast(err.Error()) })
			return
		}
		if len(paths) == 0 {
			return
		}
		item, err := p.installArchive(paths[0])
		if err != nil {
			current.Post(func() { current.Toast(err.Error()) })
			return
		}
		current.Post(func() {
			p.mu.Lock()
			p.plugins = append(p.plugins, item)
			items := append([]webPlugin(nil), p.plugins...)
			p.index = buildSearchIndex(items)
			p.mu.Unlock()
			p.signal.Set(items)
			if ctx.Save != nil {
				ctx.Save()
			}
			if ctx.Refresh != nil {
				ctx.Refresh()
			}
		})
	}()
}

func (p *WebPlugins) addURLPlugin(raw string, ctx plugin.SettingsContext) error {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return errors.New(weblocales.Catalog.Say("invalidWebLink", nil))
	}
	item := webPlugin{ID: uuid.NewString(), Name: parsed.Hostname(), URL: parsed.String(), Enabled: true}
	p.mu.Lock()
	p.plugins = append(p.plugins, item)
	items := append([]webPlugin(nil), p.plugins...)
	p.index = buildSearchIndex(items)
	p.mu.Unlock()
	p.signal.Set(items)
	if ctx.Save != nil {
		ctx.Save()
	}
	if ctx.Refresh != nil {
		ctx.Refresh()
	}
	return nil
}

func (p *WebPlugins) installArchive(source string) (webPlugin, error) {
	if p.root == "" {
		return webPlugin{}, localizedWebPluginError("webPluginDirectoryUnavailable", nil)
	}
	id := uuid.NewString()
	temporary := filepath.Join(p.root, "."+id+".tmp")
	directory := filepath.Join(p.root, id)
	if err := os.RemoveAll(temporary); err != nil {
		return webPlugin{}, localizedWebPluginError("webPluginImportFailed", err)
	}
	if err := os.MkdirAll(temporary, 0o750); err != nil {
		return webPlugin{}, localizedWebPluginError("webPluginImportFailed", err)
	}
	var extractErr error
	if strings.EqualFold(filepath.Ext(source), ".tar") {
		extractErr = extractTar(source, temporary)
	} else {
		extractErr = extractZip(source, temporary)
	}
	if extractErr != nil {
		_ = os.RemoveAll(temporary)
		return webPlugin{}, localizedWebPluginError("webPluginImportFailed", extractErr)
	}
	contentRoot, err := findPluginContentRoot(temporary, source)
	if err != nil {
		_ = os.RemoveAll(temporary)
		return webPlugin{}, localizedWebPluginError("webPluginImportFailed", err)
	}
	icon, err := os.ReadFile(filepath.Join(contentRoot, "favicon.ico")) // #nosec G304 -- temporary is created under the app data root.
	if err != nil {
		_ = os.RemoveAll(temporary)
		return webPlugin{}, localizedWebPluginError("webPluginMissingFavicon", err)
	}
	if _, err = os.Stat(filepath.Join(contentRoot, "index.html")); err != nil { // #nosec G304 -- temporary is created under the app data root.
		_ = os.RemoveAll(temporary)
		return webPlugin{}, localizedWebPluginError("webPluginMissingIndex", err)
	}
	iconPNG, err := faviconPNG(icon)
	if err != nil {
		_ = os.RemoveAll(temporary)
		return webPlugin{}, localizedWebPluginError("webPluginImportFailed", fmt.Errorf("decode favicon.ico: %w", err))
	}
	if err = os.WriteFile(filepath.Join(contentRoot, "favicon.png"), iconPNG, 0o600); err != nil { // #nosec G703 -- temporary is created under the app data root.
		_ = os.RemoveAll(temporary)
		return webPlugin{}, localizedWebPluginError("webPluginImportFailed", fmt.Errorf("save favicon.png: %w", err))
	}
	if err = os.RemoveAll(directory); err != nil {
		_ = os.RemoveAll(temporary)
		return webPlugin{}, localizedWebPluginError("webPluginImportFailed", err)
	}
	if err = os.Rename(contentRoot, directory); err != nil {
		_ = os.RemoveAll(temporary)
		return webPlugin{}, localizedWebPluginError("webPluginImportFailed", err)
	}
	if contentRoot != temporary {
		_ = os.RemoveAll(temporary)
	}
	name := strings.TrimSuffix(filepath.Base(source), filepath.Ext(source))
	return webPlugin{
		ID:        id,
		Name:      name,
		Enabled:   true,
		Directory: directory,
		IconPNG:   iconPNG,
	}, nil
}

func findPluginContentRoot(temporary, source string) (string, error) {
	contentRoots := []string{temporary}
	archiveName := strings.TrimSuffix(filepath.Base(source), filepath.Ext(source))
	contentRoots = append(contentRoots, filepath.Join(temporary, archiveName))
	var lastErr error
	for _, contentRoot := range contentRoots {
		info, err := os.Stat(filepath.Join(contentRoot, "favicon.ico"))
		if err == nil && !info.IsDir() {
			return contentRoot, nil
		}
		if err != nil {
			lastErr = err
			continue
		}
		lastErr = errors.New("favicon.ico is a directory")
	}
	return "", localizedWebPluginError("webPluginMissingFavicon", lastErr)
}

func localizedWebPluginError(key string, cause error) error {
	message := weblocales.Catalog.Say(key, nil)
	if cause == nil {
		return errors.New(message)
	}
	return fmt.Errorf("%s: %w", message, cause)
}

func extractZip(source, destination string) error {
	archive, err := zip.OpenReader(source)
	if err != nil {
		return fmt.Errorf("open Web plugin archive: %w", err)
	}
	defer func() { _ = archive.Close() }()
	seen := make(map[string]struct{}, len(archive.File))
	var name string
	for _, file := range archive.File {
		name, err = getArchiveName(file.Name)
		if err != nil {
			return err
		}
		input, openErr := file.Open()
		if openErr != nil {
			return openErr
		}
		err = writeArchiveEntry(destination, seen, name, file.Mode(), file.FileInfo().IsDir(), input)
		_ = input.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

func extractTar(source, destination string) error {
	input, err := os.Open(source) // #nosec G304 -- source is selected by the user through the native file picker.
	if err != nil {
		return fmt.Errorf("open Web plugin archive: %w", err)
	}
	defer func() { _ = input.Close() }()
	reader := tar.NewReader(input)
	seen := make(map[string]struct{})
	var header *tar.Header
	var name string
	for {
		header, err = reader.Next()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("read tar archive: %w", err)
		}
		name, err = getArchiveName(header.Name)
		if err != nil {
			return err
		}
		if header.Typeflag != tar.TypeReg && header.Typeflag != tar.TypeDir {
			return fmt.Errorf("archive entry %q has unsupported type", name)
		}
		err = writeArchiveEntry(destination, seen, name, header.FileInfo().Mode(), header.FileInfo().IsDir(), reader)
		if err != nil {
			return err
		}
	}
}

func writeArchiveEntry(destination string, seen map[string]struct{}, name string, mode os.FileMode, directory bool, input io.Reader) error {
	if _, exists := seen[name]; exists {
		return fmt.Errorf("duplicate archive entry %q", name)
	}
	seen[name] = struct{}{}
	archivepath := filepath.Join(destination, filepath.FromSlash(name))
	if directory {
		return os.MkdirAll(archivepath, 0o750)
	}
	if mode&os.ModeSymlink != 0 {
		return fmt.Errorf("archive entry %q is a symbolic link", name)
	}
	if err := os.MkdirAll(filepath.Dir(archivepath), 0o750); err != nil {
		return err
	}
	output, err := os.OpenFile(archivepath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600) // #nosec G304 -- path is normalized below the temporary extraction root.
	if err != nil {
		return err
	}
	written, copyErr := io.Copy(output, io.LimitReader(input, maxArchiveEntrySize+1))
	closeErr := output.Close()
	if copyErr == nil && written > maxArchiveEntrySize {
		copyErr = fmt.Errorf("archive entry %q exceeds the size limit", name)
	}
	if copyErr != nil {
		return copyErr
	}
	return closeErr
}

func getArchiveName(name string) (string, error) {
	clean := path.Clean(strings.ReplaceAll(name, "\\", "/"))
	if clean == "." || clean == ".." || strings.HasPrefix(clean, "../") || strings.HasPrefix(clean, "/") {
		return "", fmt.Errorf("invalid archive path %q", name)
	}
	return clean, nil
}

func faviconPNG(data []byte) ([]byte, error) {
	image, err := ico.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	var output bytes.Buffer
	if err = png.Encode(&output, image); err != nil {
		return nil, err
	}
	return output.Bytes(), nil
}

func equalPlugins(a, b []webPlugin) bool {
	if len(a) != len(b) {
		return false
	}
	for index := range a {
		if a[index].ID != b[index].ID || a[index].Name != b[index].Name || a[index].URL != b[index].URL || a[index].Enabled != b[index].Enabled {
			return false
		}
	}
	return true
}

func (p *WebPlugins) startServer() {
	mux := http.NewServeMux()
	mux.HandleFunc("/plugins/", p.serve)
	listener, listenErr := net.Listen("tcp", "127.0.0.1:0")
	if listenErr != nil {
		log.Printf("start Web plugin server: %v", listenErr)
		return
	}
	p.baseURL = "http://" + listener.Addr().String()
	p.server = &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	log.Printf("Web plugin server listening at %s", p.baseURL)
	go func() {
		if err := p.server.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("Web plugin server: %v", err)
		}
	}()
}

func (p *WebPlugins) serve(writer http.ResponseWriter, request *http.Request) {
	clean := path.Clean(request.URL.Path)
	parts := strings.Split(strings.TrimPrefix(clean, "/"), "/")
	if len(parts) < 2 || parts[0] != "plugins" {
		http.NotFound(writer, request)
		return
	}
	id := parts[1]
	p.mu.RLock()
	item, found := p.pluginByID(id)
	p.mu.RUnlock()
	if !found {
		http.NotFound(writer, request)
		return
	}
	relative := "/"
	if len(parts) > 2 {
		relative += strings.TrimPrefix(clean, "/plugins/"+id+"/")
	}
	if relative == "/index.html" {
		relative = "/"
	}
	clone := request.Clone(request.Context())
	clone.URL = &url.URL{Path: relative, RawQuery: request.URL.RawQuery}
	filePath := filepath.Join(item.Directory, filepath.FromSlash(strings.TrimPrefix(relative, "/")))
	if _, err := os.Stat(filePath); err != nil && path.Ext(relative) == "" { // #nosec G703 -- relative is cleaned and rooted under the selected plugin directory.
		clone.URL.Path = "/"
	}
	http.FileServer(http.Dir(item.Directory)).ServeHTTP(writer, clone)
}

func (p *WebPlugins) openWindow(id string) error {
	p.mu.Lock()
	item, found := p.pluginByID(id)
	if !found {
		p.mu.Unlock()
		return fmt.Errorf("web plugin %q was not found", id)
	}
	current := p.windows[id]
	if current == nil {
		current = &webWindow{view: ui.NewSignal[*mygo.WebView](nil)}
		current.window = mygo.NewWindow(mygo.WindowOptions{
			Title:           item.Name,
			Width:           windowWidth,
			Height:          windowHeight,
			BackgroundColor: appstyle.PluginWindowBackground,
			Hidden:          true,
			Content:         ui.View(current.viewContent),
		})
		if len(item.IconPNG) > 0 {
			if err := current.window.SetIcon(item.IconPNG); err != nil {
				log.Printf("set Web plugin window icon: %v", err)
			}
		}
		window := current.window
		current.window.OnClose(func(event *mygo.CloseEvent) {
			if event.Quitting {
				return
			}
			event.PreventDefault()
			window.Hide()
		})
		p.windows[id] = current
	}
	window := current.window
	view := current.view
	baseURL := p.baseURL
	targetURL := item.URL
	p.mu.Unlock()
	if view.Peek() == nil {
		if targetURL == "" && baseURL == "" {
			return errors.New("web plugin server is unavailable")
		}
		if targetURL == "" {
			targetURL = baseURL + "/plugins/" + id + "/index.html"
		}
		webView, err := window.NewWebView(mygo.WebViewOptions{
			URL:             targetURL,
			Page:            mygo.PageOptions{Untrusted: true},
			BackgroundColor: appstyle.PluginWindowBackground,
		})
		if err != nil {
			return err
		}
		webView.Page().OnDidFailLoad(func(loadErr *mygo.LoadError) {
			log.Printf("load Web plugin %s: %v", id, loadErr)
		})
		view.Set(webView)
	}
	window.Show()
	return nil
}

func (p *WebPlugins) pluginByID(id string) (webPlugin, bool) {
	for _, item := range p.plugins {
		if item.ID == id {
			return item, true
		}
	}
	return webPlugin{}, false
}

func (w *webWindow) viewContent() {
	ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(mygostyle.Fill), mygostyle.Align(mygostyle.Stretch)).Children(func() {
		ui.Dynamic(func() {
			if view := w.view.Get(); view != nil {
				ui.WebView(view).Style(mygostyle.Grow(1))
			}
		})
	})
}

func (p *WebPlugins) Close() {
	p.mu.Lock()
	for _, current := range p.windows {
		current.window.Destroy()
	}
	p.windows = make(map[string]*webWindow)
	server := p.server
	p.server = nil
	p.mu.Unlock()
	if server != nil {
		_ = server.Close()
	}
}
