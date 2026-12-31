// Package web manages user-uploaded Web plugins.
package web

import (
	"bytes"
	"cmp"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"image/png"
	"log"
	"net"
	"net/http"
	"net/url"
	"path"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/alanjm0532/godock/internal/components/multiurl"
	"github.com/alanjm0532/godock/internal/constants"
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
	windowWidth      = 1280
	windowHeight     = 900
	maxTabTitleRunes = 14
)

// This icon is used for Web plugins that do not provide a favicon.
//
//go:embed assets/default.png
var defaultIconPNG []byte

//go:embed assets/web-link.png
var webLinkIconPNG []byte

type storedPlugin struct {
	ID             string   `json:"id"`
	Name           string   `json:"name"`
	URL            string   `json:"url,omitempty"`
	URLs           []string `json:"urls,omitempty"`
	Enabled        *bool    `json:"enabled,omitempty"`
	SearchKeywords []string `json:"searchKeywords,omitempty"`
}

type settings struct {
	Plugins []storedPlugin `json:"plugins"`
}

type webPlugin struct {
	ID             string
	Name           string
	URL            string
	URLs           []string
	Enabled        bool
	IconPNG        []byte
	SearchKeywords []string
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

type webTab struct {
	ID       string
	PluginID string
	URL      string
	Name     *ui.Signal[string]
	View     *mygo.WebView
}

type webWindow struct {
	window   *mygo.Window
	tabs     *ui.Signal[[]*webTab]
	selected *ui.Signal[int]
}

// WebPlugins provides uploaded Web bundles and web links as search results.
type WebPlugins struct {
	mu            sync.RWMutex
	files         *util.PluginFiles
	plugins       []webPlugin
	signal        *ui.Signal[[]webPlugin]
	index         *searchIndex
	drafts        map[string]*webDraft
	icons         map[string]*ui.Bitmap
	urlDialog     *ui.Signal[bool]
	urlEditID     *ui.Signal[string]
	window        *webWindow
	server        *http.Server
	baseURL       string
	writeSettings func(any) error
}

func New() *WebPlugins {
	p := &WebPlugins{
		signal:    ui.NewSignalFunc[[]webPlugin](nil, equalPlugins),
		index:     buildSearchIndex(nil),
		drafts:    make(map[string]*webDraft),
		icons:     make(map[string]*ui.Bitmap),
		urlDialog: ui.NewSignal(false),
		urlEditID: ui.NewSignal(""),
	}
	var err error
	p.files, err = util.OpenPluginData(p)
	if err != nil {
		log.Printf("open Web plugin data directory: %v", err)
		return p
	}
	p.startServer()
	return p
}

func (p *WebPlugins) Manifest() plugin.Manifest {
	return plugin.Manifest{
		ID:               constants.WebPluginID,
		Name:             weblocales.WebPluginsName(),
		Description:      weblocales.WebPluginsDescription(),
		Priority:         constants.WebPriority,
		SettingsPriority: constants.WebSettingsPriority,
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
	slices.SortStableFunc(matches, func(a, b util.PrefixMatch) int { return cmp.Compare(a.Score, b.Score) })
	results := make([]plugin.Result, 0, len(matches))
	for rank, match := range matches {
		if err := ctx.Err(); err != nil {
			return nil
		}
		item := index.plugins[match.ItemIndex]
		results = append(results, plugin.Result{
			ID:         item.ID,
			UniqueKey:  item.ID,
			PluginID:   constants.WebPluginID,
			Display:    plugin.Display{Mode: plugin.DisplayModeSingleLine, Title: item.Name, Icon: plugin.DataIcon(item.IconPNG)},
			Index:      rank,
			Executable: true,
			Payload:    webPayload{ID: item.ID},
		})
	}
	return results
}

func buildSearchIndex(plugins []webPlugin) *searchIndex {
	snapshot := append([]webPlugin(nil), plugins...)
	keywords := make([][]string, len(snapshot))
	for pluginIndex, item := range snapshot {
		if item.Enabled {
			keywords[pluginIndex] = util.NormalizeSearchKeywords(append([]string{item.Name}, item.SearchKeywords...))
		}
	}
	index := &searchIndex{
		cache:   util.NewPrefixMatchCache(keywords),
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
		loadedPlugin := webPlugin{
			ID: item.ID, Name: item.Name, URL: item.URL, URLs: slices.Clone(item.URLs), Enabled: enabled,
			SearchKeywords: util.NormalizeSearchKeywords(item.SearchKeywords),
		}
		if len(loadedPlugin.URLs) == 0 && item.URL != "" {
			loadedPlugin.URLs = []string{item.URL}
		}
		if len(loadedPlugin.URLs) > 0 {
			loadedPlugin.URL = loadedPlugin.URLs[0]
			loadedPlugin.IconPNG = webLinkIconPNG
		}
		if len(loadedPlugin.URLs) > 0 {
			loaded = append(loaded, loadedPlugin)
			continue
		}
		if p.files == nil {
			continue
		}
		iconPNG, err := readBundleIcon(p.files, item.ID)
		if err != nil {
			log.Printf("load Web plugin %s: %v", item.ID, err)
			continue
		}
		loadedPlugin.IconPNG = iconPNG
		loaded = append(loaded, loadedPlugin)
	}
	p.mu.Lock()
	p.plugins = loaded
	p.index = buildSearchIndex(loaded)
	p.mu.Unlock()
	p.signal.Set(append([]webPlugin(nil), loaded...))
	return nil
}

func readBundleIcon(files *util.PluginFiles, id string) ([]byte, error) {
	bundle, err := files.OpenSubdir(id)
	if err != nil {
		return nil, err
	}
	defer func() { _ = bundle.Close() }()
	if err = bundle.CheckFile("index.html"); err != nil {
		return nil, err
	}
	iconPNG, err := bundle.ReadFile("favicon.png")
	if err == nil {
		return iconPNG, nil
	}
	return defaultIconPNG, nil
}

func (p *WebPlugins) SettingsData() (any, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return snapshotSettings(p.plugins), nil
}

func (p *WebPlugins) SetSettingsWriter(write func(any) error) {
	p.writeSettings = write
}

func snapshotSettings(plugins []webPlugin) settings {
	items := make([]storedPlugin, 0, len(plugins))
	for _, item := range plugins {
		enabled := item.Enabled
		items = append(items, storedPlugin{
			ID: item.ID, Name: item.Name, URL: item.URL, URLs: slices.Clone(item.URLs), Enabled: &enabled,
			SearchKeywords: item.SearchKeywords,
		})
	}
	return settings{Plugins: items}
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
			p.urlEditID.Set("")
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
		editID := p.urlEditID.Peek()
		initialURLs := p.pluginURLsForEdit(editID)
		input := multiurl.New(
			initialURLs,
			weblocales.Catalog.Say("webLinkURLPlaceholder", nil),
			weblocales.Catalog.Say("addWebLinkURL", nil),
			weblocales.Catalog.Say("removeWebLinkURL", nil),
		)
		add := func() {
			var err error
			if editID == "" {
				err = p.addURLPlugin(input.Values(), ctx)
			} else {
				err = p.editURLPlugin(editID, input.Values(), ctx)
			}
			if err != nil {
				ui.Current().Toast(err.Error())
				return
			}
			p.urlDialog.Set(false)
		}
		panel.Label(weblocales.Catalog.Say("webLinkURL", nil)).Style(mygostyle.Gap(12))
		input.Render()
		ui.Row().Style(mygostyle.Direction(mygostyle.Horizontal), mygostyle.Justify(mygostyle.End), mygostyle.Gap(8)).Children(func() {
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
				if item.URL != "" {
					ui.Button("").Label(weblocales.Catalog.Say("editWebLink", nil)).Tooltip(weblocales.Catalog.Say("editWebLink", nil)).Style(appstyle.SettingsIconButton).Children(func() {
						ui.Icon(editPluginIcon).Style(appstyle.SettingsActionIcon)
					}).OnClick(func() {
						p.urlEditID.Set(item.ID)
						p.urlDialog.Set(true)
					})
				}
				ui.Button("").Label(weblocales.OpenWebPlugin()).Tooltip(weblocales.OpenWebPlugin()).Style(appstyle.SettingsIconButton).Children(func() {
					ui.Icon(openPluginIcon).Style(appstyle.SettingsActionIcon)
				}).OnClick(func() {
					if err := p.openWindow(item.ID); err != nil {
						ui.Current().Toast(err.Error())
					}
				})
				ui.Button("").Label(weblocales.RemoveWebPlugin()).Tooltip(weblocales.RemoveWebPlugin()).Style(appstyle.SettingsIconButton).Children(func() {
					ui.Icon(removePluginIcon).Style(appstyle.SettingsActionIcon)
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

func (p *WebPlugins) KeywordSettingsEntries() []plugin.KeywordSettingsEntry {
	items := p.signal.Get()
	entries := make([]plugin.KeywordSettingsEntry, 0, len(items))
	for _, item := range items {
		entries = append(entries, plugin.KeywordSettingsEntry{
			ID:   item.ID,
			Name: item.Name,
			LoadKeywords: func() []string {
				p.mu.RLock()
				defer p.mu.RUnlock()
				current, _ := p.pluginByID(item.ID)
				return current.SearchKeywords
			},
			SaveKeywords: func(words []string) error {
				return p.setKeywords(item.ID, words)
			},
		})
	}
	return entries
}

func (p *WebPlugins) setKeywords(id string, words []string) error {
	p.mu.Lock()
	index := slices.IndexFunc(p.plugins, func(item webPlugin) bool { return item.ID == id })
	if index < 0 {
		p.mu.Unlock()
		return fmt.Errorf("unknown Web plugin %q", id)
	}
	items := slices.Clone(p.plugins)
	items[index].SearchKeywords = words
	if err := p.writeSettings(snapshotSettings(items)); err != nil {
		p.mu.Unlock()
		log.Printf("save Web plugin %s search keywords: %v", id, err)
		return err
	}
	p.plugins = items
	p.index = buildSearchIndex(items)
	p.mu.Unlock()
	p.signal.Set(items)
	return nil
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
			if current := p.window; current != nil {
				for tabIndex, tab := range current.tabs.Peek() {
					if tab.PluginID == id {
						tab.Name.Set(limitTabTitle(name))
						if current.selected.Peek() == tabIndex {
							current.window.SetTitle(name)
						}
						break
					}
				}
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
	var localBundle bool
	for _, item := range p.plugins {
		if item.ID == id {
			localBundle = item.URL == ""
			continue
		}
		filtered = append(filtered, item)
	}
	p.plugins = filtered
	p.index = buildSearchIndex(filtered)
	current := p.window
	p.mu.Unlock()
	if current != nil {
		current.removeTabsByPluginID(id)
	}
	delete(p.drafts, id)
	if localBundle && p.files != nil {
		if err := p.files.RemoveSubdir(id); err != nil {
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
		file, err := util.PickImportFile(mygo.OpenDialogOptions{
			Title:   weblocales.ChooseWebPlugin(),
			Filters: []mygo.FileFilter{{Name: weblocales.WebPluginArchive(), Extensions: []string{"zip", "tar"}}},
		})
		if err != nil {
			current.Post(func() { current.Toast(err.Error()) })
			return
		}
		if file == nil {
			return
		}
		defer func() { _ = file.Close() }()
		item, err := p.installArchive(file)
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

func (p *WebPlugins) addURLPlugin(rawURLs []string, ctx plugin.SettingsContext) error {
	urls, name, err := parseURLList(rawURLs)
	if err != nil {
		return err
	}
	item := webPlugin{ID: uuid.NewString(), Name: name, URL: urls[0], URLs: urls, Enabled: true, IconPNG: webLinkIconPNG}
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

func (p *WebPlugins) pluginURLsForEdit(id string) []string {
	p.mu.RLock()
	defer p.mu.RUnlock()
	item, found := p.pluginByID(id)
	if !found || item.URL == "" {
		return nil
	}
	if len(item.URLs) > 0 {
		return slices.Clone(item.URLs)
	}
	return []string{item.URL}
}

func (p *WebPlugins) editURLPlugin(id string, rawURLs []string, ctx plugin.SettingsContext) error {
	urls, _, err := parseURLList(rawURLs)
	if err != nil {
		return err
	}
	p.mu.Lock()
	index := slices.IndexFunc(p.plugins, func(item webPlugin) bool { return item.ID == id && item.URL != "" })
	if index < 0 {
		p.mu.Unlock()
		return fmt.Errorf("web link plugin %q was not found", id)
	}
	items := slices.Clone(p.plugins)
	items[index].URL = urls[0]
	items[index].URLs = urls
	p.plugins = items
	p.index = buildSearchIndex(items)
	current := p.window
	p.mu.Unlock()
	if current != nil {
		current.removeTabsByPluginID(id)
	}
	p.signal.Set(items)
	if ctx.Save != nil {
		ctx.Save()
	}
	if ctx.Refresh != nil {
		ctx.Refresh()
	}
	return nil
}

func parseURLList(rawURLs []string) ([]string, string, error) {
	urls := make([]string, 0, len(rawURLs))
	name := ""
	for _, rawURL := range rawURLs {
		parsed, err := url.Parse(rawURL)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
			return nil, "", errors.New(weblocales.Catalog.Say("invalidWebLink", nil))
		}
		if len(urls) == 0 {
			name = parsed.Hostname()
		}
		urls = append(urls, parsed.String())
	}
	if len(urls) == 0 {
		return nil, "", errors.New(weblocales.Catalog.Say("invalidWebLink", nil))
	}
	return urls, name, nil
}

func (p *WebPlugins) installArchive(source *util.ImportFile) (webPlugin, error) {
	if p.files == nil {
		return webPlugin{}, localizedWebPluginError("webPluginDirectoryUnavailable", nil)
	}
	id := uuid.NewString()
	var iconPNG []byte
	var prepareErr error
	err := p.files.InstallDir(id, func(destination *util.PluginFiles) (string, error) {
		var contentRoot string
		contentRoot, iconPNG, prepareErr = prepareArchive(source, destination)
		return contentRoot, prepareErr
	})
	if prepareErr != nil {
		return webPlugin{}, prepareErr
	}
	if err != nil {
		return webPlugin{}, localizedWebPluginError("webPluginImportFailed", err)
	}
	return webPlugin{
		ID:      id,
		Name:    source.Stem(),
		Enabled: true,
		IconPNG: iconPNG,
	}, nil
}

func prepareArchive(source *util.ImportFile, destination *util.PluginFiles) (string, []byte, error) {
	if err := util.ExtractArchive(source, destination); err != nil {
		return "", nil, localizedWebPluginError("webPluginImportFailed", err)
	}
	contentRoot, err := findPluginContentRoot(destination, source.Stem())
	if err != nil {
		return "", nil, localizedWebPluginError("webPluginImportFailed", err)
	}
	iconPNG := defaultIconPNG
	icon, err := destination.ReadFile(path.Join(contentRoot, "favicon.ico"))
	if err == nil {
		iconPNG, err = faviconPNG(icon)
		if err != nil {
			return "", nil, localizedWebPluginError("webPluginImportFailed", fmt.Errorf("decode favicon.ico: %w", err))
		}
		if err = destination.WriteFile(path.Join(contentRoot, "favicon.png"), iconPNG); err != nil {
			return "", nil, localizedWebPluginError("webPluginImportFailed", fmt.Errorf("save favicon.png: %w", err))
		}
	}
	return contentRoot, iconPNG, nil
}

func findPluginContentRoot(destination *util.PluginFiles, archiveName string) (string, error) {
	contentRoots := []string{"."}
	if archiveName != "" && archiveName != "." && archiveName != ".." {
		contentRoots = append(contentRoots, archiveName)
	}
	var lastErr error
	for _, contentRoot := range contentRoots {
		lastErr = destination.CheckFile(path.Join(contentRoot, "index.html"))
		if lastErr == nil {
			return contentRoot, nil
		}
	}
	return "", localizedWebPluginError("webPluginMissingIndex", lastErr)
}

func localizedWebPluginError(key string, cause error) error {
	message := weblocales.Catalog.Say(key, nil)
	if cause == nil {
		return errors.New(message)
	}
	return fmt.Errorf("%s: %w", message, cause)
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
		if a[index].ID != b[index].ID || a[index].Name != b[index].Name || a[index].URL != b[index].URL ||
			!slices.Equal(a[index].URLs, b[index].URLs) ||
			a[index].Enabled != b[index].Enabled || !slices.Equal(a[index].SearchKeywords, b[index].SearchKeywords) {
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
	server := &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	p.server = server
	log.Printf("Web plugin server listening at %s", p.baseURL)
	go func() {
		if err := server.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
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
	if !found || item.URL != "" {
		http.NotFound(writer, request)
		return
	}
	relative := "/" + strings.Join(parts[2:], "/")
	p.files.ServeStatic(writer, request, id, relative)
}

func (p *WebPlugins) openWindow(id string) error {
	p.mu.Lock()
	item, found := p.pluginByID(id)
	if !found {
		p.mu.Unlock()
		return fmt.Errorf("web plugin %q was not found", id)
	}
	current := p.window
	if current == nil {
		current = &webWindow{
			tabs:     ui.NewSignalFunc[[]*webTab](nil, nil),
			selected: ui.NewSignal(-1),
		}
		current.window = mygo.NewWindow(mygo.WindowOptions{
			Title:           item.Name,
			Width:           windowWidth,
			Height:          windowHeight,
			BackgroundColor: appstyle.WindowBackground,
			Hidden:          true,
			Content:         appstyle.View(current.viewContent),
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
		p.window = current
	}
	window := current.window
	baseURL := p.baseURL
	p.mu.Unlock()
	targetURLs, err := item.webViewURLs(baseURL)
	if err != nil {
		return err
	}
	tabs := slices.Clone(current.tabs.Peek())
	newTabs := make([]*webTab, 0, len(targetURLs))
	selected := -1
	for index, tab := range tabs {
		if tab.PluginID == id {
			selected = index
			break
		}
	}
	for targetIndex, targetURL := range targetURLs {
		tabID := fmt.Sprintf("%s:%d", id, targetIndex)
		existing := slices.IndexFunc(tabs, func(tab *webTab) bool {
			return tab.ID == tabID && tab.URL == targetURL
		})
		if existing >= 0 {
			continue
		}
		webView, createErr := window.NewWebView(mygo.WebViewOptions{
			URL:             targetURL,
			Page:            mygo.PageOptions{Untrusted: false},
			BackgroundColor: appstyle.WindowBackground,
		})
		if createErr != nil {
			for _, tab := range newTabs {
				tab.View.Destroy()
			}
			return createErr
		}
		webView.Page().OnDidFailLoad(func(loadErr *mygo.LoadError) {
			log.Printf("load Web plugin %s: %v", id, loadErr)
		})
		tab := &webTab{
			ID:       tabID,
			PluginID: id,
			URL:      targetURL,
			Name:     ui.NewSignal(limitTabTitle(item.Name)),
			View:     webView,
		}
		tabs = append(tabs, tab)
		newTabs = append(newTabs, tab)
		tab.View.Page().OnPageTitleUpdated(func(event *mygo.TitleEvent) {
			tab.Name.Set(limitTabTitle(event.Title))
			if slices.Index(current.tabs.Peek(), tab) == current.selected.Peek() {
				window.SetTitle(event.Title)
			}
		})
		if selected < 0 {
			selected = len(tabs) - 1
		}
	}
	current.tabs.Set(tabs)
	current.selected.Set(selected)
	window.SetTitle(tabs[selected].Name.Peek())
	window.Show()
	return nil
}

func (item webPlugin) webViewURLs(baseURL string) ([]string, error) {
	if len(item.URLs) > 0 {
		return slices.Clone(item.URLs), nil
	}
	if item.URL != "" {
		return []string{item.URL}, nil
	}
	if baseURL == "" {
		return nil, errors.New("web plugin server is unavailable")
	}
	return []string{baseURL + "/plugins/" + item.ID + "/index.html"}, nil
}

func (p *WebPlugins) pluginByID(id string) (webPlugin, bool) {
	for _, item := range p.plugins {
		if item.ID == id {
			return item, true
		}
	}
	return webPlugin{}, false
}

func limitTabTitle(title string) string {
	runes := []rune(strings.TrimSpace(title))
	if len(runes) > maxTabTitleRunes {
		return string(runes[:maxTabTitleRunes])
	}
	return string(runes)
}

func (w *webWindow) viewContent() {
	ui.Watch(w.selected.Get, func(index, _ int) {
		items := w.tabs.Peek()
		if index >= 0 && index < len(items) {
			w.window.SetTitle(items[index].Name.Peek())
		}
	})
	ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(mygostyle.Fill), mygostyle.Align(mygostyle.Stretch)).Children(func() {
		ui.Show(func() bool { return len(w.tabs.Get()) > 1 }, func() {
			ui.Row().Style(appstyle.DocumentTabBar).Children(func() {
				tabs := ui.TabsBase(w.selected)
				tabs.List.Style(appstyle.DocumentTabList).Scrollbars(false).Children(func() {
					ui.For(w.tabs, func(item *webTab) string { return item.ID }, func(item *webTab) {
						tabs.Tab().Label(item.Name).Style(appstyle.DocumentTab).Children(func() {
							ui.Text(item.Name).Style(appstyle.DocumentTabName)
							tabs.CloseButton().Style(appstyle.DocumentCloseTab).Children(func() {
								ui.Text("×").Style(appstyle.DocumentCloseTabText)
							})
						})
					})
				})
				tabs.OnClose(w.removeTab)
			})
		})
		ui.Column().Style(mygostyle.Grow(1), mygostyle.MinWidth(0), mygostyle.MinHeight(0)).Children(func() {
			ui.For(w.tabs, func(item *webTab) string { return item.ID }, func(item *webTab) {
				ui.OnCleanup(func() { item.View.Destroy() })
				ui.WebView(item.View).Style(mygostyle.Grow(1), mygostyle.Width(mygostyle.Fill), mygostyle.Height(mygostyle.Fill)).Hidden(func() bool {
					return w.currentTab() != item
				})
			})
		})
	})
}

func (w *webWindow) currentTab() *webTab {
	items := w.tabs.Get()
	index := w.selected.Get()
	if index < 0 || index >= len(items) {
		return nil
	}
	return items[index]
}

func (w *webWindow) removeTab(index int) {
	items := w.tabs.Peek()
	if index < 0 || index >= len(items) {
		return
	}
	selected := w.selected.Peek()
	items = slices.Delete(slices.Clone(items), index, index+1)
	if len(items) == 0 {
		w.tabs.Set(items)
		w.selected.Set(-1)
		w.window.Hide()
		return
	}
	if selected > index {
		selected--
	}
	if selected < 0 {
		selected = 0
	}
	if selected >= len(items) {
		selected = len(items) - 1
	}
	w.tabs.Set(items)
	w.selected.Set(selected)
	w.window.SetTitle(items[selected].Name.Peek())
}

func (w *webWindow) removeTabsByPluginID(id string) {
	for {
		index := slices.IndexFunc(w.tabs.Peek(), func(item *webTab) bool { return item.PluginID == id })
		if index < 0 {
			return
		}
		w.removeTab(index)
	}
}

func (p *WebPlugins) Close() {
	p.mu.Lock()
	if p.window != nil {
		p.window.window.Destroy()
	}
	p.window = nil
	server := p.server
	p.server = nil
	p.mu.Unlock()
	if server != nil {
		_ = server.Close()
	}
	if p.files != nil {
		_ = p.files.Close()
	}
}
