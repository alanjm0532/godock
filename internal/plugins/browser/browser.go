// Package browser opens URLs and searches the web with a configurable engine.
package browser

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/alanjm0532/godock/internal/app/entity"
	"github.com/alanjm0532/godock/internal/components/iconselect"
	"github.com/alanjm0532/godock/internal/constants"
	appstyle "github.com/alanjm0532/godock/internal/style"
	"github.com/alanjm0532/godock/internal/util"
	browserLocales "github.com/alanjm0532/godock/locales"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/google/uuid"
)

// These icons are packaged with the application so showing a result never
// performs a network request.
//
//go:embed assets/google.png
var googleIcon []byte

//go:embed assets/bing.png
var bingIcon []byte

//go:embed assets/gpt.png
var gptIcon []byte

//go:embed assets/baidu.png
var baiduIcon []byte

//go:embed assets/browser.png
var browserIcon []byte

//go:embed assets/history.png
var historyIcon []byte

const (
	maxRecentSearches      = 100
	maxRecentSearchResults = 2
)

type Engine struct {
	ID       string      `json:"id"`
	Name     string      `json:"name"`
	Template string      `json:"template"`
	BuiltIn  bool        `json:"builtIn"`
	Icon     entity.Icon `json:"-"`
}

type settings struct {
	DefaultEngine  Engine   `json:"defaultEngine"`
	Engines        []Engine `json:"engines"`
	RecentSearches []string `json:"recentSearches"`
}

type engineDraft struct {
	name     *ui.Signal[string]
	template *ui.Signal[string]
}

type browserPayload struct {
	URL      string
	Query    string
	EngineID string
}

func iconForEngine(engine Engine) entity.Icon {
	if !engine.Icon.Empty() {
		return engine.Icon
	}
	return entity.DataIcon(browserIcon)
}

// Plugin opens a URL directly, or opens a search URL using the selected engine.
type Browser struct {
	mu             sync.RWMutex
	engines        []Engine
	defaultEngine  Engine
	engineSignal   *ui.Signal[[]Engine]
	defaultSignal  *ui.Signal[string]
	drafts         map[string]*engineDraft
	settingIcons   map[string]*ui.Bitmap
	recentSearches []string
	savedSearches  []string
	searchCache    *util.PrefixMatchCache
	ticker         *time.Ticker
	done           chan struct{}
	wait           sync.WaitGroup
	save           func()
}

func New() *Browser {
	engines := defaultEngines()
	return &Browser{
		engines:       engines,
		defaultEngine: engines[0],
		engineSignal:  ui.NewSignalFunc(append([]Engine(nil), engines...), equalEngines),
		defaultSignal: ui.NewSignal(engines[0].ID),
		drafts:        make(map[string]*engineDraft),
		settingIcons:  make(map[string]*ui.Bitmap),
		searchCache:   util.NewPrefixMatchCache(nil),
	}
}

func defaultEngines() []Engine {
	return []Engine{
		{ID: "google", Name: browserLocales.BrowserGoogle(), Template: "https://www.google.com/search?q=%s", BuiltIn: true, Icon: entity.DataIcon(googleIcon)},
		{ID: "bing", Name: browserLocales.BrowserBing(), Template: "https://www.bing.com/search?q=%s", BuiltIn: true, Icon: entity.DataIcon(bingIcon)},
		{ID: "gpt", Name: browserLocales.BrowserGpt(), Template: "https://chatgpt.com/?q=%s", BuiltIn: true, Icon: entity.DataIcon(gptIcon)},
		{ID: "baidu", Name: browserLocales.BrowserBaidu(), Template: "https://www.baidu.com/s?wd=%s", BuiltIn: true, Icon: entity.DataIcon(baiduIcon)},
	}
}

func (p *Browser) Manifest() entity.Manifest {
	return entity.Manifest{
		ID:               constants.BrowserPluginID,
		Name:             browserLocales.BrowserName(),
		Description:      browserLocales.BrowserDescription(),
		Priority:         constants.BrowserPriority,
		SettingsPriority: constants.BrowserSettingsPriority,
		SearchEmptyQuery: false,
		SupportsTabPress: true,
	}
}

func (p *Browser) Search(ctx context.Context, request entity.SearchRequest) []entity.Result {
	query := request.Query
	if destination, direct := buildDestination(query); direct {
		return []entity.Result{{
			ID:         destination,
			UniqueKey:  destination,
			PluginID:   constants.BrowserPluginID,
			Display:    entity.Display{Mode: entity.DisplayModeSingleLine, Title: browserLocales.BrowserOpenURL() + " " + query, Icon: entity.DataIcon(browserIcon)},
			Executable: true,
			Payload:    browserPayload{URL: destination},
		}}
	}

	p.mu.RLock()
	// Keep the engine, history slice and cache from the same state snapshot.
	engine := p.defaultEngine
	recentSearches := append([]string(nil), p.recentSearches...)
	searchCache := p.searchCache
	p.mu.RUnlock()
	if engine.Template == "" {
		return nil
	}
	results := make([]entity.Result, 0, 1)
	// Prefix matches become reusable history results.
	for _, match := range searchCache.Match(query) {
		historyQuery := recentSearches[match.ItemIndex]
		// The current query already has its own result below.
		if strings.EqualFold(historyQuery, query) {
			continue
		}
		if len(results) >= maxRecentSearchResults || request.Limit > 0 && len(results) >= request.Limit-1 {
			break
		}
		if err := ctx.Err(); err != nil {
			return nil
		}
		result := p.resultForEngine(entity.Result{
			UniqueKey:  "history:" + historyQuery,
			PluginID:   constants.BrowserPluginID,
			Display:    entity.Display{Mode: entity.DisplayModeTwoLine},
			Executable: true,
		}, engine, historyQuery)
		results = append(results, result)
	}
	// Keep the action for the query itself after the optional history results.
	result := p.resultForEngine(entity.Result{
		PluginID:   constants.BrowserPluginID,
		Display:    entity.Display{Mode: entity.DisplayModeSingleLine},
		Executable: true,
	}, engine, query)
	result.UniqueKey = result.ID
	return append(results, result)
}

func (p *Browser) resultForEngine(result entity.Result, engine Engine, query string) entity.Result {
	destination := expandTemplate(engine.Template, query)
	result.ID = destination
	result.Payload = browserPayload{URL: destination, Query: query, EngineID: engine.ID}
	engineTitle := p.engineName(engine.ID) + browserLocales.BrowserSearch()
	if result.Display.Mode == entity.DisplayModeTwoLine {
		result.Display.Title = query
		result.Display.Subtitle = engineTitle
		result.Display.Icon = entity.DataIcon(historyIcon)
	} else {
		result.Display.Title = engineTitle + " " + query
		result.Display.Icon = iconForEngine(engine)
	}
	return result
}

func (p *Browser) OnTabPress(request entity.TabPressRequest) entity.TabPressResponse {
	payload, ok := entity.PayloadAs[browserPayload](request.Result)
	if !ok || payload.Query == "" {
		return entity.TabPressResponse{}
	}

	p.mu.RLock()
	engines := slices.Clone(p.engines)
	p.mu.RUnlock()
	engines = slices.DeleteFunc(engines, func(engine Engine) bool {
		return strings.TrimSpace(engine.Template) == ""
	})
	if len(engines) == 0 {
		return entity.TabPressResponse{}
	}

	current := slices.IndexFunc(engines, func(engine Engine) bool { return engine.ID == payload.EngineID })
	next := engines[(current+1)%len(engines)]
	if next.ID == payload.EngineID {
		return entity.TabPressResponse{}
	}
	result := p.resultForEngine(request.Result, next, payload.Query)
	return entity.TabPressResponse{
		Action: entity.TabPressRefreshResult,
		Result: &result,
	}
}

func (p *Browser) Execute(ctx context.Context, request entity.ExecuteRequest) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	payload, ok := entity.PayloadAs[browserPayload](request.Result)
	if !ok || payload.URL == "" {
		return fmt.Errorf("browser result has invalid URL")
	}
	if err := mygo.Shell.OpenExternal(payload.URL); err != nil {
		return err
	}
	if payload.Query != "" {
		p.recordSearch(payload.Query)
	}
	return nil
}

func buildDestination(query string) (string, bool) {
	if parsed, err := url.Parse(query); err == nil && parsed.Host != "" {
		return query, true
	}
	// Desktop URI handlers require a scheme for bare domains.
	parsed, err := url.Parse("https://" + query)
	if err == nil && parsed.Host != "" && strings.Contains(parsed.Hostname(), ".") {
		return parsed.String(), true
	}
	return "", false
}

func expandTemplate(template, query string) string {
	encoded := url.QueryEscape(query)
	return strings.Replace(template, "%s", encoded, 1)
}

func (p *Browser) LoadSettings(raw json.RawMessage) error {
	if len(raw) == 0 {
		return nil
	}
	var value settings
	if err := json.Unmarshal(raw, &value); err != nil {
		return err
	}
	engines := append(defaultEngines(), sanitizeCustomEngines(value.Engines)...)
	selected := value.DefaultEngine
	if !containsEngine(engines, selected.ID) {
		selected = engines[0]
	}
	recentSearches := normalizeSearches(value.RecentSearches)
	p.mu.Lock()
	p.recentSearches = recentSearches
	p.savedSearches = append([]string(nil), recentSearches...)
	p.searchCache = buildSearchCache(recentSearches)
	p.mu.Unlock()
	p.setState(engines, selected.ID)
	return nil
}

func (p *Browser) SettingsData() (any, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	custom := make([]Engine, 0, len(p.engines))
	for _, engine := range p.engines {
		if !engine.BuiltIn {
			custom = append(custom, engine)
		}
	}
	recentSearches := append([]string(nil), p.recentSearches...)
	return settings{DefaultEngine: p.defaultEngine, Engines: custom, RecentSearches: recentSearches}, nil
}

func (p *Browser) StartSettingsTimer(save func()) {
	p.save = save
	ticker := time.NewTicker(time.Minute)
	done := make(chan struct{})
	p.ticker = ticker
	p.done = done
	p.wait.Go(func() {
		for {
			select {
			case <-ticker.C:
				p.saveIfChanged()
			case <-done:
				return
			}
		}
	})
}

func (p *Browser) StopSettingsTimer() {
	if p.ticker == nil {
		return
	}
	p.ticker.Stop()
	close(p.done)
	p.wait.Wait()
	p.ticker = nil
	p.done = nil
	p.saveIfChanged()
}

func (p *Browser) saveIfChanged() {
	p.mu.RLock()
	recentSearches := append([]string(nil), p.recentSearches...)
	savedSearches := append([]string(nil), p.savedSearches...)
	p.mu.RUnlock()
	if slices.Equal(recentSearches, savedSearches) {
		return
	}
	p.save()
	p.mu.Lock()
	p.savedSearches = recentSearches
	p.mu.Unlock()
}

func (p *Browser) recordSearch(query string) {
	if _, direct := buildDestination(query); direct {
		return
	}
	p.mu.Lock()
	updated := []string{query}
	for _, recentQuery := range p.recentSearches {
		if recentQuery != query {
			updated = append(updated, recentQuery)
		}
	}
	if len(updated) > maxRecentSearches {
		updated = updated[:maxRecentSearches]
	}
	p.recentSearches = updated
	p.searchCache = buildSearchCache(updated)
	p.mu.Unlock()
}

func buildSearchCache(searches []string) *util.PrefixMatchCache {
	keywords := make([][]string, len(searches))
	for index, search := range searches {
		keywords[index] = []string{search}
	}
	return util.NewPrefixMatchCache(keywords)
}

func normalizeSearches(searches []string) []string {
	result := make([]string, 0, len(searches))
	seen := make(map[string]struct{}, len(searches))
	for _, search := range searches {
		if search == "" {
			continue
		}
		if _, direct := buildDestination(search); direct {
			continue
		}
		if _, exists := seen[search]; exists {
			continue
		}
		seen[search] = struct{}{}
		result = append(result, search)
		if len(result) == maxRecentSearches {
			break
		}
	}
	return result
}

func (p *Browser) RenderSettings(ctx entity.SettingsContext) {
	ui.Row().Style(appstyle.SettingsRow).Children(func() {
		ui.Column().Style(appstyle.SettingsRowText).Children(func() {
			ui.Text(browserLocales.BrowserDefaultSearchEngine()).Style(appstyle.SettingsLabel)
			ui.Text(browserLocales.BrowserDefaultSearchEngineDescription()).Style(appstyle.SettingsDescription)
		})
		p.engineSelector(ctx)
	})
	ui.Row().Style(appstyle.SettingsRow).Children(func() {
		ui.Column().Style(appstyle.SettingsRowText).Children(func() {
			ui.Text(browserLocales.BrowserSettingsDescription()).Style(appstyle.SettingsDescription)
		})
		ui.Button(browserLocales.BrowserAddSearchEngine()).Style(appstyle.SettingsActionButton).OnClick(func() {
			p.addEngine()
			if ctx.Save != nil {
				ctx.Save()
			}
		})
	})
	ui.Dynamic(func() {
		engines := p.engineSignal.Get()
		customEngines := make([]Engine, 0, len(engines))
		for _, engine := range engines {
			if !engine.BuiltIn {
				customEngines = append(customEngines, engine)
			}
		}
		ui.For(customEngines, func(engine Engine) string { return engine.ID }, func(engine Engine) {
			p.engineRow(engine, ctx)
		})
	})
}

func (p *Browser) engineSelector(ctx entity.SettingsContext) {
	options := func() []iconselect.Option {
		engines := p.engineSignal.Peek()
		options := make([]iconselect.Option, 0, len(engines))
		for _, engine := range engines {
			options = append(options, iconselect.Option{Value: engine.ID, Icon: p.settingBitmap(engine)})
		}
		return options
	}
	selectedIcon := func(id string) ui.ImageSource {
		return p.settingBitmap(p.engineByID(id))
	}
	trigger := iconselect.New(p.defaultSignal, options, p.engineName, selectedIcon)
	trigger.Label(browserLocales.BrowserDefaultSearchEngine()).OnChange(func() {
		p.setDefault(p.defaultSignal.Peek())
		if ctx.Save != nil {
			ctx.Save()
		}
	})
}

func (p *Browser) settingBitmap(engine Engine) *ui.Bitmap {
	if bitmap := p.settingIcons[engine.ID]; bitmap != nil {
		return bitmap
	}
	data := engine.Icon.Data
	if len(data) == 0 {
		data = browserIcon
	}
	bitmap, _ := ui.DecodeBitmap(data)
	p.settingIcons[engine.ID] = bitmap
	return bitmap
}

func (p *Browser) engineByID(id string) Engine {
	p.mu.RLock()
	defer p.mu.RUnlock()
	for _, engine := range p.engines {
		if engine.ID == id {
			return engine
		}
	}
	return Engine{}
}

func (p *Browser) engineName(id string) string {
	p.mu.RLock()
	defer p.mu.RUnlock()
	for _, engine := range p.engines {
		if engine.ID == id {
			if engine.BuiltIn {
				switch engine.ID {
				case "google":
					return browserLocales.BrowserGoogle()
				case "bing":
					return browserLocales.BrowserBing()
				case "gpt":
					return browserLocales.BrowserGpt()
				case "baidu":
					return browserLocales.BrowserBaidu()
				}
			}
			return engine.Name
		}
	}
	return id
}

func (p *Browser) engineRow(engine Engine, ctx entity.SettingsContext) {
	if engine.BuiltIn {
		ui.Row().Style(appstyle.SettingsRow).Children(func() {
			ui.Column().Style(appstyle.SettingsRowText).Children(func() {
				ui.Text(engine.Name).Style(appstyle.SettingsLabel)
				ui.Text(engine.Template).Style(appstyle.SettingsDescription)
			})
		})
		return
	}
	draft := p.draft(engine)
	ui.Column().Style(appstyle.SettingsEngineRow).Children(func() {
		ui.Row().Style(appstyle.SettingsRow).Children(func() {
			ui.TextInput(draft.name).Placeholder(browserLocales.BrowserEngineName()).Label(browserLocales.BrowserEngineName()).OnChange(func() {
				p.updateEngine(engine.ID, draft.name.Peek(), draft.template.Peek())
				if ctx.Save != nil {
					ctx.Save()
				}
			}).Style(appstyle.SettingsEngineName)
			ui.Show(func() bool { return !engine.BuiltIn }, func() {
				ui.Button(browserLocales.BrowserRemove()).Style(appstyle.SettingsButton).OnClick(func() {
					p.removeEngine(engine.ID)
					if ctx.Save != nil {
						ctx.Save()
					}
				})
			})
		})
		ui.TextInput(draft.template).Placeholder(browserLocales.BrowserEngineTemplatePlaceholder()).Label(browserLocales.BrowserEngineTemplate()).OnChange(func() {
			p.updateEngine(engine.ID, draft.name.Peek(), draft.template.Peek())
			if ctx.Save != nil {
				ctx.Save()
			}
		}).Style(appstyle.SettingsEngineTemplate)
	})
}

func (p *Browser) draft(engine Engine) *engineDraft {
	if draft := p.drafts[engine.ID]; draft != nil {
		return draft
	}
	draft := &engineDraft{name: ui.NewSignal(engine.Name), template: ui.NewSignal(engine.Template)}
	p.drafts[engine.ID] = draft
	return draft
}

func (p *Browser) setDefault(id string) {
	p.mu.Lock()
	for _, engine := range p.engines {
		if engine.ID == id {
			p.defaultEngine = engine
			break
		}
	}
	p.mu.Unlock()
}

func (p *Browser) updateEngine(id, name, template string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for i := range p.engines {
		if p.engines[i].ID == id {
			p.engines[i].Name = name
			p.engines[i].Template = template
			return
		}
	}
}

func (p *Browser) addEngine() {
	p.mu.Lock()
	id := "custom-" + uuid.NewString()
	engine := Engine{ID: id, Name: browserLocales.BrowserCustomSearchEngine(), Template: "https://www.google.com/search?q=%s"}
	p.engines = append(p.engines, engine)
	engines := append([]Engine(nil), p.engines...)
	p.mu.Unlock()
	p.engineSignal.Set(engines)
}

func (p *Browser) removeEngine(id string) {
	p.mu.Lock()
	if len(p.engines) <= 1 {
		p.mu.Unlock()
		return
	}
	for _, engine := range p.engines {
		if engine.ID == id && engine.BuiltIn {
			p.mu.Unlock()
			return
		}
	}
	filtered := p.engines[:0]
	for _, engine := range p.engines {
		if engine.ID != id {
			filtered = append(filtered, engine)
		}
	}
	p.engines = append([]Engine(nil), filtered...)
	if p.defaultEngine.ID == id {
		p.defaultEngine = p.engines[0]
	}
	selected := p.defaultEngine.ID
	engines := append([]Engine(nil), p.engines...)
	p.mu.Unlock()
	delete(p.drafts, id)
	p.defaultSignal.Set(selected)
	p.engineSignal.Set(engines)
}

func (p *Browser) setState(engines []Engine, selected string) {
	p.mu.Lock()
	p.engines = append([]Engine(nil), engines...)
	p.defaultEngine = Engine{}
	for _, engine := range p.engines {
		if engine.ID == selected {
			p.defaultEngine = engine
			break
		}
	}
	if p.defaultEngine.ID == "" && len(p.engines) > 0 {
		p.defaultEngine = p.engines[0]
	}
	p.mu.Unlock()
	p.defaultSignal.Set(selected)
	p.engineSignal.Set(append([]Engine(nil), engines...))
}

func sanitizeEngines(engines []Engine) []Engine {
	builtIns := defaultEngines()
	builtInByID := make(map[string]Engine, len(builtIns))
	for _, engine := range builtIns {
		builtInByID[engine.ID] = engine
	}
	seen := make(map[string]bool, len(engines))
	result := make([]Engine, 0, len(engines))
	for _, engine := range engines {
		engine.ID = strings.TrimSpace(engine.ID)
		engine.Name = strings.TrimSpace(engine.Name)
		engine.Template = strings.TrimSpace(engine.Template)
		if engine.ID == "" || engine.Name == "" || engine.Template == "" || seen[engine.ID] {
			continue
		}
		if builtIn, ok := builtInByID[engine.ID]; ok {
			engine = builtIn
		}
		seen[engine.ID] = true
		result = append(result, engine)
	}
	return result
}

func sanitizeCustomEngines(engines []Engine) []Engine {
	engines = sanitizeEngines(engines)
	custom := make([]Engine, 0, len(engines))
	for _, engine := range engines {
		if !engine.BuiltIn {
			custom = append(custom, engine)
		}
	}
	return custom
}

func containsEngine(engines []Engine, id string) bool {
	for _, engine := range engines {
		if engine.ID == id {
			return true
		}
	}
	return false
}

func equalEngines(a, b []Engine) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].ID != b[i].ID || a[i].Name != b[i].Name || a[i].Template != b[i].Template || a[i].BuiltIn != b[i].BuiltIn || !a[i].Icon.Equal(b[i].Icon) {
			return false
		}
	}
	return true
}
