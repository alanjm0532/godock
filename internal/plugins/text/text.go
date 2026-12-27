// Package text provides a multi-tab rich text editor with local recovery files.
package text

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"path/filepath"
	"slices"
	"strings"

	textLocales "github.com/alanjm0532/godock/internal/plugins/text/locales"
	"github.com/alanjm0532/godock/internal/style"
	"github.com/alanjm0532/godock/internal/util"
	"github.com/alanjm0532/godock/pkg/plugin"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/richtext"
	"github.com/google/uuid"
)

const (
	pluginID    = "text"
	recoveryExt = ".json"
)

var searchKeywords = map[string]struct{}{
	"text": {},
	"txt":  {},
	"note": {},
}

type tab struct {
	ID   string
	Name string
	Path string
	Doc  *richtext.Document

	closed bool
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

// Text is a rich text editor plugin with persistent tabs and recovery files.
// UI state and lifecycle methods belong to the main thread. Only recovery
// snapshots are shared with the background saver.
type Text struct {
	win      *mygo.Window
	files    *util.PluginFiles
	tabs     *ui.Signal[[]*tab]
	selected *ui.Signal[int]

	recovery     recoveryState
	saveSettings func()
	timerStop    chan struct{}
	timerDone    chan struct{}
	timerWake    chan struct{}
	closed       bool
}

func New() *Text {
	p := &Text{
		tabs:     ui.NewSignalFunc[[]*tab]([]*tab{}, nil),
		selected: ui.NewSignal(-1),
	}
	p.recovery.restore(settings{Tabs: []storedTab{}, Selected: -1}, false)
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
	title := textLocales.Catalog.Say("textName", nil)
	if _, ok := searchKeywords[query]; !ok && query != strings.ToLower(title) {
		return nil
	}
	return []plugin.Result{{
		ID:        "open",
		UniqueKey: "open",
		PluginID:  pluginID,
		Display: plugin.Display{
			Mode:  plugin.DisplayModeSingleLine,
			Title: title,
			Icon:  plugin.DataIcon(textIcon),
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
	mygo.App.WhenReady(p.openWindow)
}

func (p *Text) openWindow() {
	if p.closed {
		return
	}
	window := p.win
	if window == nil {
		window = mygo.NewWindow(mygo.WindowOptions{
			Title:           textLocales.Catalog.Say("textName", nil),
			Width:           windowWidth,
			Height:          windowHeight,
			BackgroundColor: style.WindowBackground,
			Content:         style.View(p.view),
		})
		p.win = window
		if err := window.SetIcon(textIcon); err != nil {
			log.Printf("set text plugin window icon: %v", err)
		}
		window.OnClose(func(e *mygo.CloseEvent) {
			if e.Quitting {
				return
			}
			e.PreventDefault()
			window.Hide()
		})
	}
	// Update provides the window context and batches initial signal changes.
	window.Update(func() {
		if !p.closed && len(p.tabs.Peek()) == 0 {
			p.addTab()
		}
	})
	window.Show()
}

func (p *Text) view() {
	ui.Watch(p.selected.Get, func(_, _ int) {
		p.snapshotSettings()
	})
	ui.Column().Style(pageStyle).Children(func() {
		p.tabBar()
		ui.Box().Style(editorBoxStyle).Children(func() {
			ui.Dynamic(func() {
				current := p.currentTab()
				if current == nil {
					ui.Text(textLocales.Catalog.Say("emptyEditor", nil)).Style(emptyEditorStyle)
					return
				}
				richtext.Editor(current.Doc, richtext.EditorOptions{
					OnChange: func() { p.markChanged(current) },
				}).Style(editorStyle)
			})
		})
	})
}

func (p *Text) tabBar() {
	ui.Row().Style(style.DocumentTabBar).Children(func() {
		tabs := ui.TabsBase(p.selected)
		tabs.List.Style(style.DocumentTabList).Scrollbars(false).Children(func() {
			ui.For(p.tabs, func(item *tab) string { return item.ID }, func(item *tab) {
				name := ui.NewSignal(item.Name)
				tabs.Tab().Label(name).Style(style.DocumentTab).Children(func() {
					ui.EditableText(name).Style(style.DocumentTabName).OnChange(func() {
						name.Set(p.renameTab(item, name.Peek()))
					})
					tabs.CloseButton().Style(style.DocumentCloseTab).Children(func() {
						ui.Text("×").Style(style.DocumentCloseTabText)
					})
				})
			})
		})
		tabs.OnClose(func(index int) { p.closeTab(index) })
		tabs.Reorder(func(from, to int) {
			items := ui.MoveItems(p.tabs.Peek(), []int{from}, to)
			p.tabs.Set(items)
			p.snapshotSettings()
		})
		ui.Button("").Style(style.DocumentNewTabButton).Label(textLocales.Catalog.Say("newTab", nil)).Children(func() {
			ui.Text("+").Style(style.DocumentNewTabText)
		}).OnClick(p.addTab)
		saveLabel := textLocales.Catalog.Say("saveAs", nil)
		ui.Button("").Style(saveButtonStyle).Label(saveLabel).Tooltip(saveLabel).Children(func() {
			ui.Icon(saveIcon).Style(saveIconStyle)
		}).
			Disabled(func() bool { return p.currentTab() == nil }).OnClick(p.saveAs)
	})
}

func (p *Text) renameTab(item *tab, name string) string {
	name = strings.TrimSpace(name)
	if !item.closed && name != "" && name != item.Name {
		item.Name = name
		p.snapshotSettings()
	}
	return item.Name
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
	newTab, err := p.newTab()
	if err != nil {
		ui.Current().Toast(err.Error())
		return
	}
	items := append(slices.Clone(p.tabs.Peek()), newTab)
	p.tabs.Set(items)
	p.selected.Set(len(items) - 1)
	p.recovery.publish(p.settingsSnapshot(), newTab.Path, recoveryFile{text: newTab.Doc.Text()})
}

func (p *Text) closeTab(index int) {
	items := p.tabs.Peek()
	if index < 0 || index >= len(items) {
		return
	}
	removed := items[index]
	removed.closed = true
	p.tabs.Set(slices.Delete(slices.Clone(items), index, index+1))
	p.recovery.publish(p.settingsSnapshot(), removed.Path, recoveryFile{remove: true})
	// A deletion follows any in-flight write on the same saver.
	if p.timerWake != nil {
		select {
		case p.timerWake <- struct{}{}:
		default:
		}
	}
}

func (p *Text) newTab() (*tab, error) {
	if p.files == nil {
		return nil, errors.New(textLocales.Catalog.Say("dataDirectoryUnavailable", nil))
	}
	id := uuid.NewString()
	path := "." + id + recoveryExt
	docText := richtext.NewText("")
	name := fmt.Sprintf("%s %d", textLocales.Catalog.Say("untitled", nil), len(p.tabs.Peek())+1)
	return &tab{ID: id, Name: name, Path: path, Doc: richtext.NewDocument(docText)}, nil
}

func (p *Text) markChanged(item *tab) {
	if !item.closed && !p.closed {
		p.recovery.queue(item.Path, recoveryFile{text: item.Doc.Text()})
	}
}

func (p *Text) saveAs() {
	item := p.currentTab()
	if item == nil {
		return
	}
	defaultName := item.Name + ".txt"
	if !filepath.IsLocal(defaultName) || strings.ContainsAny(defaultName, "<>:\"/\\|?*") {
		defaultName = textLocales.Catalog.Say("untitled", nil) + ".txt"
	}
	saved, err := util.SaveExportFile(mygo.SaveDialogOptions{
		Parent:      p.win,
		Title:       textLocales.Catalog.Say("saveText", nil),
		DefaultPath: defaultName,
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
		loaded = append(loaded, &tab{ID: id, Name: name, Path: path, Doc: richtext.NewDocument(documentText)})
	}
	p.tabs.Set(loaded)
	p.selected.Set(value.Selected)
	if p.selected.Peek() < 0 || p.selected.Peek() >= len(loaded) {
		p.selected.Set(len(loaded) - 1)
	}
	p.recovery.restore(p.settingsSnapshot(), len(loaded) != len(value.Tabs) || p.selected.Peek() != value.Selected)
	return nil
}

func (p *Text) SettingsData() (any, error) {
	return p.recovery.settingsData(), nil
}

func (p *Text) settingsSnapshot() settings {
	items := make([]storedTab, 0, len(p.tabs.Peek()))
	for _, item := range p.tabs.Peek() {
		items = append(items, storedTab{ID: item.ID, Name: item.Name, Path: item.Path})
	}
	return settings{Tabs: items, Selected: p.selected.Peek()}
}

func (p *Text) snapshotSettings() {
	p.recovery.publish(p.settingsSnapshot(), "", recoveryFile{})
}

func (p *Text) StartSettingsTimer(save func()) {
	if p.closed || p.timerStop != nil {
		return
	}
	p.saveSettings = save
	p.timerStop = make(chan struct{})
	p.timerDone = make(chan struct{})
	p.timerWake = make(chan struct{}, 1)
	stop, done := p.timerStop, p.timerDone
	wake := p.timerWake
	state, files := &p.recovery, p.files
	go func() {
		defer close(done)
		state.run(files, save, stop, wake)
	}()
}

func (p *Text) StopSettingsTimer() {
	stop, done := p.timerStop, p.timerDone
	if stop == nil {
		return
	}
	// Capture the final selection here; the saver never calls back into UI
	// while the main thread waits for it to finish.
	p.snapshotSettings()
	close(stop)
	<-done
	p.timerStop, p.timerDone, p.timerWake = nil, nil, nil
}

func (p *Text) Close() {
	if p.closed {
		return
	}
	p.closed = true
	p.StopSettingsTimer()
	p.snapshotSettings()
	// Also drain edits made without a running timer, or retry a failed
	// final write. This saver starts only after the previous one has exited.
	done := make(chan struct{})
	state, files, save := &p.recovery, p.files, p.saveSettings
	go func() {
		defer close(done)
		state.flush(files, save)
	}()
	<-done
	window := p.win
	p.win = nil
	if window != nil {
		window.Destroy()
	}
	if p.files != nil {
		_ = p.files.Close()
	}
}
