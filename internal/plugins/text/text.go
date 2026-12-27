// Package text provides a multi-tab rich text editor with local recovery files.
package text

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	textLocales "github.com/alanjm0532/godock/internal/plugins/text/locales"
	"github.com/alanjm0532/godock/internal/style"
	"github.com/alanjm0532/godock/internal/util"
	"github.com/alanjm0532/godock/pkg/plugin"
	"github.com/egoist/mygo"
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/richtext"
	"github.com/google/uuid"
)

const (
	pluginID       = "text"
	recoveryExt    = ".json"
	autosavePeriod = time.Second
)

type tab struct {
	ID   string
	Name string
	Path string
	Doc  *richtext.Document

	pending richtext.Text
	dirty   bool
	closed  bool
}

type storedTab struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Path string `json:"path"`
}

type settings struct {
	Tabs     []storedTab `json:"tabs"`
	Selected int         `json:"selected"`
}

type pendingWrite struct {
	tab  *tab
	path string
	text richtext.Text
}

// Text is a rich text editor plugin with persistent tabs and recovery files.
type Text struct {
	mu       sync.RWMutex
	win      *mygo.Window
	files    *util.PluginFiles
	tabs     *ui.Signal[[]*tab]
	selected *ui.Signal[int]

	settingsDirty bool
	saveSettings  func()
	timerStop     chan struct{}
	timerDone     chan struct{}
}

func New() *Text {
	p := &Text{
		tabs:     ui.NewSignalFunc[[]*tab]([]*tab{}, nil),
		selected: ui.NewSignal(-1),
	}
	var err error
	p.files, err = util.OpenPluginData(p)
	if err != nil {
		log.Printf("open text plugin data directory: %v", err)
	}
	return p
}

func (p *Text) Manifest() plugin.Manifest {
	return plugin.Manifest{
		ID:               pluginID,
		Name:             textLocales.Catalog.Say("textName", nil),
		Version:          "1.0.0",
		Description:      textLocales.Catalog.Say("textDescription", nil),
		Priority:         160,
		SettingsPriority: 500,
		SearchEmptyQuery: false,
	}
}

func (p *Text) Search(ctx context.Context, request plugin.SearchRequest) []plugin.Result {
	query := strings.ToLower(strings.TrimSpace(request.Query))
	switch query {
	case "text", "txt", "note", "文本", "编辑", "文本编辑器":
	default:
		return nil
	}
	return []plugin.Result{{
		ID:        "open",
		UniqueKey: "open",
		PluginID:  pluginID,
		Display: plugin.Display{
			Mode:  plugin.DisplayModeSingleLine,
			Title: textLocales.Catalog.Say("textName", nil),
		},
		Index:      0,
		Executable: true,
	}}
}

func (p *Text) Execute(ctx context.Context, request plugin.ExecuteRequest) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	p.OpenWindow()
	return nil
}

func (p *Text) OpenWindow() {
	p.mu.Lock()
	if len(p.tabs.Peek()) == 0 {
		newTab, err := p.newTabLocked()
		if err != nil {
			p.mu.Unlock()
			ui.Current().Toast(err.Error())
			return
		}
		p.tabs.Set([]*tab{newTab})
		p.selected.Set(0)
		p.settingsDirty = true
	}
	if p.win == nil {
		p.win = mygo.NewWindow(mygo.WindowOptions{
			Title:           textLocales.Catalog.Say("textName", nil),
			Width:           windowWidth,
			Height:          windowHeight,
			BackgroundColor: style.WindowBackground,
			Content:         style.View(p.view),
		})
		window := p.win
		window.OnClose(func(e *mygo.CloseEvent) {
			if e.Quitting {
				return
			}
			e.PreventDefault()
			window.Hide()
		})
	}
	window := p.win
	p.mu.Unlock()
	window.Show()
}

func (p *Text) view() {
	ui.Watch(p.selected.Get, func(_, _ int) {
		p.mu.Lock()
		p.settingsDirty = true
		p.mu.Unlock()
	})
	ui.Column().Style(pageStyle).Children(func() {
		p.tabBar()
		p.toolbar()
		ui.Box().Style(editorBoxStyle).Children(func() {
			ui.Dynamic(func() {
				current := p.currentTab()
				if current == nil {
					ui.Text(textLocales.Catalog.Say("emptyEditor", nil)).Style(emptyEditorStyle)
					return
				}
				richtext.Editor(current.Doc, richtext.EditorOptions{
					Label:    current.Name,
					OnChange: func() { p.markChanged(current) },
				}).Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(mygostyle.Fill), mygostyle.MinHeight(0))
			})
		})
	})
}

func (p *Text) tabBar() {
	ui.Row().Style(tabBarStyle).Children(func() {
		tabs := ui.TabsBase(p.selected)
		tabs.List.Style(tabListStyle).Scrollbars(false).Children(func() {
			ui.For(p.tabs, func(item *tab) string { return item.ID }, func(item *tab) {
				tabs.Tab().Label(item.Name).Style(tabStyle).Children(func() {
					ui.Text(item.Name).Style(tabNameStyle)
					tabs.CloseButton().Style(closeTabStyle).Children(func() {
						ui.Text("×").Style(closeTabTextStyle)
					})
				})
			})
		})
		tabs.OnClose(func(index int) { p.closeTab(index) })
		tabs.Reorder(func(from, to int) {
			p.mu.Lock()
			items := ui.MoveItems(p.tabs.Peek(), []int{from}, to)
			p.tabs.Set(items)
			p.settingsDirty = true
			p.mu.Unlock()
		})
		ui.Button("").Style(newTabButtonStyle).Label(textLocales.Catalog.Say("newTab", nil)).Children(func() {
			ui.Text("+").Style(newTabTextStyle)
		}).OnClick(p.addTab)
	})
}

func (p *Text) toolbar() {
	ui.Row().Style(toolbarStyle).Children(func() {
		ui.Dynamic(func() {
			current := p.currentTab()
			if current == nil {
				return
			}
			p.formatButton(current, "B", textLocales.Catalog.Say("bold", nil), current.Doc.ToggleBold)
			p.formatButton(current, "I", textLocales.Catalog.Say("italic", nil), current.Doc.ToggleItalic)
			p.formatButton(current, "U", textLocales.Catalog.Say("underline", nil), current.Doc.ToggleUnderline)
			p.formatButton(current, "S", textLocales.Catalog.Say("strikethrough", nil), current.Doc.ToggleStrikethrough)
			p.formatButton(current, "Code", textLocales.Catalog.Say("inlineCode", nil), current.Doc.ToggleCode)
			p.formatButton(current, "H1", textLocales.Catalog.Say("heading1", nil), func() { current.Doc.SetHeading(1) })
			p.formatButton(current, "H2", textLocales.Catalog.Say("heading2", nil), func() { current.Doc.SetHeading(2) })
		})
		ui.Box().Style(toolbarSpacerStyle)
		ui.Button(textLocales.Catalog.Say("saveAs", nil)).Style(toolbarButtonStyle).OnClick(p.saveAs)
	})
}

func (p *Text) formatButton(item *tab, text, label string, action func()) {
	ui.Button(text).Style(toolbarButtonStyle).Label(label).OnClick(func() {
		action()
		p.markChanged(item)
	})
}

func (p *Text) currentTab() *tab {
	items := p.tabs.Get()
	index := p.selected.Get()
	if index < 0 || index >= len(items) {
		return nil
	}
	return items[index]
}

func (p *Text) addTab() {
	p.mu.Lock()
	newTab, err := p.newTabLocked()
	if err != nil {
		p.mu.Unlock()
		ui.Current().Toast(err.Error())
		return
	}
	items := append(slices.Clone(p.tabs.Peek()), newTab)
	p.tabs.Set(items)
	p.selected.Set(len(items) - 1)
	p.settingsDirty = true
	p.mu.Unlock()
}

func (p *Text) closeTab(index int) {
	p.mu.Lock()
	items := p.tabs.Peek()
	if index < 0 || index >= len(items) {
		p.mu.Unlock()
		return
	}
	removed := items[index]
	removed.closed = true
	p.tabs.Set(slices.Delete(slices.Clone(items), index, index+1))
	p.settingsDirty = true
	p.mu.Unlock()
	if err := p.files.Remove(removed.Path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Printf("remove text recovery file %s: %v", removed.Path, err)
	}
}

func (p *Text) newTabLocked() (*tab, error) {
	if p.files == nil {
		return nil, errors.New(textLocales.Catalog.Say("dataDirectoryUnavailable", nil))
	}
	id := uuid.NewString()
	path := "." + id + recoveryExt
	docText := richtext.NewText("")
	if err := p.writeTextFile(path, docText); err != nil {
		return nil, err
	}
	name := fmt.Sprintf("%s %d", textLocales.Catalog.Say("untitled", nil), len(p.tabs.Peek())+1)
	return &tab{ID: id, Name: name, Path: path, Doc: richtext.NewDocument(docText), pending: docText}, nil
}

func (p *Text) markChanged(item *tab) {
	text := item.Doc.Text()
	p.mu.Lock()
	item.pending = text
	item.dirty = true
	p.mu.Unlock()
}

func (p *Text) saveAs() {
	item := p.currentTab()
	if item == nil {
		return
	}
	saved, err := util.SaveExportFile(mygo.SaveDialogOptions{
		Parent:      p.win,
		Title:       textLocales.Catalog.Say("saveText", nil),
		DefaultPath: item.Name + ".txt",
		Filters:     []mygo.FileFilter{{Name: textLocales.Catalog.Say("textFiles", nil), Extensions: []string{"txt"}}},
	}, ".txt", []byte(item.Doc.Text().PlainText()))
	if err != nil {
		ui.Current().Toast(err.Error())
		return
	}
	if saved {
		ui.Current().Toast(textLocales.Catalog.Say("fileSaved", nil))
	}
}

func (p *Text) LoadSettings(raw json.RawMessage) error {
	if p.files == nil {
		return errors.New("text plugin directory is unavailable")
	}
	var value settings
	if err := json.Unmarshal(raw, &value); err != nil {
		return err
	}
	loaded := make([]*tab, 0, len(value.Tabs))
	for _, item := range value.Tabs {
		path := item.Path
		if !filepath.IsLocal(path) || filepath.Base(path) != path || path == "." {
			continue
		}
		rawText, err := p.files.ReadFile(path)
		if err != nil {
			log.Printf("load text recovery file %s: %v", path, err)
			continue
		}
		var documentText richtext.Text
		if err := documentText.UnmarshalJSON(rawText); err != nil {
			documentText = richtext.NewText(string(rawText))
		}
		id := item.ID
		if id == "" {
			id = uuid.NewString()
		}
		name := item.Name
		if name == "" {
			name = textLocales.Catalog.Say("untitled", nil)
		}
		loaded = append(loaded, &tab{ID: id, Name: name, Path: path, Doc: richtext.NewDocument(documentText), pending: documentText})
	}
	p.mu.Lock()
	p.tabs.Set(loaded)
	p.selected.Set(value.Selected)
	if p.selected.Peek() < 0 || p.selected.Peek() >= len(loaded) {
		p.selected.Set(len(loaded) - 1)
	}
	p.settingsDirty = len(loaded) != len(value.Tabs)
	p.mu.Unlock()
	return nil
}

func (p *Text) SettingsData() (any, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	items := make([]storedTab, 0, len(p.tabs.Peek()))
	for _, item := range p.tabs.Peek() {
		items = append(items, storedTab{ID: item.ID, Name: item.Name, Path: item.Path})
	}
	return settings{Tabs: items, Selected: p.selected.Peek()}, nil
}

func (p *Text) StartSettingsTimer(save func()) {
	p.mu.Lock()
	if p.timerStop != nil {
		p.mu.Unlock()
		return
	}
	p.saveSettings = save
	p.timerStop = make(chan struct{})
	p.timerDone = make(chan struct{})
	stop, done := p.timerStop, p.timerDone
	p.mu.Unlock()
	go func() {
		ticker := time.NewTicker(autosavePeriod)
		defer ticker.Stop()
		defer close(done)
		for {
			select {
			case <-ticker.C:
				p.flushDirty()
				p.flushSettings()
			case <-stop:
				p.flushDirty()
				p.flushSettings()
				return
			}
		}
	}()
}

func (p *Text) StopSettingsTimer() {
	p.mu.Lock()
	stop, done := p.timerStop, p.timerDone
	p.timerStop = nil
	p.timerDone = nil
	p.mu.Unlock()
	if stop == nil {
		return
	}
	close(stop)
	<-done
}

func (p *Text) flushDirty() {
	p.mu.RLock()
	writes := make([]pendingWrite, 0)
	for _, item := range p.tabs.Peek() {
		if item.dirty && !item.closed {
			writes = append(writes, pendingWrite{tab: item, path: item.Path, text: item.pending})
		}
	}
	p.mu.RUnlock()
	for _, item := range writes {
		p.mu.Lock()
		if item.tab.closed {
			p.mu.Unlock()
			continue
		}
		err := p.writeTextFile(item.path, item.text)
		if err == nil && item.tab.pending.Same(item.text) {
			item.tab.dirty = false
		}
		p.mu.Unlock()
		if err != nil {
			log.Printf("save text recovery file %s: %v", item.path, err)
		}
	}
}

func (p *Text) flushSettings() {
	p.mu.Lock()
	if !p.settingsDirty || p.saveSettings == nil {
		p.mu.Unlock()
		return
	}
	save := p.saveSettings
	p.settingsDirty = false
	p.mu.Unlock()
	save()
}

func (p *Text) Close() {
	p.StopSettingsTimer()
	p.flushDirty()
	p.mu.Lock()
	window := p.win
	p.win = nil
	p.mu.Unlock()
	if window != nil {
		window.Destroy()
	}
	if p.files != nil {
		_ = p.files.Close()
	}
}

func (p *Text) writeTextFile(path string, text richtext.Text) error {
	data, err := text.MarshalJSON()
	if err != nil {
		return err
	}
	return p.files.WriteFile(path, data)
}
