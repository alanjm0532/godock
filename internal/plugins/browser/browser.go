// Package browser opens URLs and searches the web with a configurable engine.
package browser

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"sync"

	browserLocales "github.com/alanjm0532/godock/internal/plugins/browser/locales"
	appstyle "github.com/alanjm0532/godock/internal/style"
	"github.com/alanjm0532/godock/pkg/plugin"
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

type Engine struct {
	ID       string      `json:"id"`
	Name     string      `json:"name"`
	Template string      `json:"template"`
	BuiltIn  bool        `json:"builtIn"`
	Icon     plugin.Icon `json:"-"`
}

type settings struct {
	DefaultEngine Engine   `json:"defaultEngine"`
	Engines       []Engine `json:"engines"`
}

type engineDraft struct {
	name     *ui.Signal[string]
	template *ui.Signal[string]
}

type browserPayload struct{ URL string }

func iconForEngine(engine Engine) plugin.Icon {
	if !engine.Icon.Empty() {
		return engine.Icon
	}
	return plugin.DataIcon(browserIcon)
}

// Plugin opens a URL directly, or opens a search URL using the selected engine.
type Browser struct {
	mu            sync.RWMutex
	engines       []Engine
	defaultEngine Engine
	engineSignal  *ui.Signal[[]Engine]
	defaultSignal *ui.Signal[string]
	drafts        map[string]*engineDraft
	settingIcons  map[string]*ui.Bitmap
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
	}
}

func defaultEngines() []Engine {
	return []Engine{
		{ID: "google", Name: browserLocales.Google(), Template: "https://www.google.com/search?q=%s", BuiltIn: true, Icon: plugin.DataIcon(googleIcon)},
		{ID: "bing", Name: browserLocales.Bing(), Template: "https://www.bing.com/search?q=%s", BuiltIn: true, Icon: plugin.DataIcon(bingIcon)},
		{ID: "gpt", Name: browserLocales.GPT(), Template: "https://chatgpt.com/?q=%s", BuiltIn: true, Icon: plugin.DataIcon(gptIcon)},
		{ID: "baidu", Name: browserLocales.Baidu(), Template: "https://www.baidu.com/s?wd=%s", BuiltIn: true, Icon: plugin.DataIcon(baiduIcon)},
	}
}

func (p *Browser) Manifest() plugin.Manifest {
	return plugin.Manifest{
		ID:               "browser",
		Name:             browserLocales.BrowserName(),
		Version:          "1.0.0",
		Description:      browserLocales.BrowserDescription(),
		Priority:         150,
		SettingsPriority: 500,
		SearchEmptyQuery: false,
	}
}

func (p *Browser) Search(ctx context.Context, request plugin.SearchRequest) []plugin.Result {
	query := request.Query
	destination, direct := buildDestination(query)
	engine := Engine{}
	if !direct {
		p.mu.RLock()
		engine = p.defaultEngine
		p.mu.RUnlock()
		if engine.Template == "" {
			return nil
		}
		destination = expandTemplate(engine.Template, query)
	}
	title := browserLocales.OpenURL() + " " + query
	icon := plugin.DataIcon(browserIcon)
	if !direct {
		title = p.engineName(engine.ID) + browserLocales.Search() + " " + query
		icon = iconForEngine(engine)
	}
	return []plugin.Result{{
		ID:         destination,
		UniqueKey:  destination,
		PluginID:   "browser",
		Display:    plugin.Display{Mode: plugin.DisplayModeSingleLine, Title: title, Icon: icon},
		Index:      0,
		Executable: true,
		Payload:    browserPayload{URL: destination},
	}}
}

func (p *Browser) Execute(ctx context.Context, request plugin.ExecuteRequest) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	payload, ok := plugin.PayloadAs[browserPayload](request.Result)
	if !ok || payload.URL == "" {
		return fmt.Errorf("browser result has invalid URL")
	}
	return mygo.Shell.OpenExternal(payload.URL)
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
	return settings{DefaultEngine: p.defaultEngine, Engines: custom}, nil
}

func (p *Browser) RenderSettings(ctx plugin.SettingsContext) {
	ui.Dynamic(func() {
		ui.Text(browserLocales.BrowserSettingsDescription()).Style(appstyle.SettingsDescription)
		ui.Row().Style(appstyle.SettingsRow).Children(func() {
			ui.Column().Style(appstyle.SettingsRowText).Children(func() {
				ui.Text(browserLocales.DefaultSearchEngine()).Style(appstyle.SettingsLabel)
				ui.Text(browserLocales.DefaultSearchEngineDescription()).Style(appstyle.SettingsDescription)
			})
			p.engineSelector(ctx)
		})
		ui.Divider()
		ui.Text(browserLocales.SearchEngines()).Style(appstyle.SettingsLabel)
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
		ui.Button(browserLocales.AddSearchEngine()).OnClick(func() {
			p.addEngine()
			if ctx.Save != nil {
				ctx.Save()
			}
		})
	})
}

func (p *Browser) engineSelector(ctx plugin.SettingsContext) {
	sel := ui.SelectBase(p.defaultSignal)
	sel.Trigger.Style(appstyle.SettingsEngineSelect).Label(browserLocales.DefaultSearchEngine()).Children(func() {
		ui.Image(func() ui.ImageSource {
			return p.settingBitmap(p.engineByID(p.defaultSignal.Get()))
		}).Style(appstyle.SettingsEngineIcon)
		ui.Text(func() string { return p.engineName(p.defaultSignal.Get()) }).Style(appstyle.SettingsEngineSelectText)
		ui.Text("⌄")
	})
	sel.Trigger.OnChange(func() {
		p.setDefault(p.defaultSignal.Peek())
		if ctx.Save != nil {
			ctx.Save()
		}
	})
	sel.Popup(func(panel ui.Element) {
		panel.Style(appstyle.SettingsEnginePopup)
		for _, engine := range p.engineSignal.Peek() {
			item := sel.Item(engine.ID).Label(func() string { return p.engineName(engine.ID) }).Style(appstyle.SettingsEngineOption)
			item.Children(func() {
				ui.Image(p.settingBitmap(engine)).Style(appstyle.SettingsEngineIcon)
				ui.Text(func() string { return p.engineName(engine.ID) })
			})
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
					return browserLocales.Google()
				case "bing":
					return browserLocales.Bing()
				case "gpt":
					return browserLocales.GPT()
				case "baidu":
					return browserLocales.Baidu()
				}
			}
			return engine.Name
		}
	}
	return id
}

func (p *Browser) engineRow(engine Engine, ctx plugin.SettingsContext) {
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
			ui.TextInput(draft.name).Placeholder(browserLocales.EngineName()).Label(browserLocales.EngineName()).OnChange(func() {
				p.updateEngine(engine.ID, draft.name.Peek(), draft.template.Peek())
				if ctx.Save != nil {
					ctx.Save()
				}
			}).Style(appstyle.SettingsEngineName)
			ui.Show(func() bool { return !engine.BuiltIn }, func() {
				ui.Button(browserLocales.Remove()).OnClick(func() {
					p.removeEngine(engine.ID)
					if ctx.Save != nil {
						ctx.Save()
					}
				})
			})
		})
		ui.TextInput(draft.template).Placeholder(browserLocales.EngineTemplatePlaceholder()).Label(browserLocales.EngineTemplate()).OnChange(func() {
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
	engine := Engine{ID: id, Name: browserLocales.CustomSearchEngine(), Template: "https://www.google.com/search?q=%s"}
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
