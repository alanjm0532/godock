// Package text provides a plain text editor backed by MyGo Documents.
package text

import (
	"context"
	_ "embed"
	"io"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/alanjm0532/godock/internal/constants"
	textLocales "github.com/alanjm0532/godock/internal/plugins/text/locales"
	"github.com/alanjm0532/godock/internal/style"
	"github.com/alanjm0532/godock/internal/util"
	"github.com/alanjm0532/godock/pkg/plugin"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

//go:embed assets/text.png
var textIcon []byte

const textExtension = "txt"

type Text struct {
	documentsOnce      sync.Once
	documents          *mygo.Documents[string]
	hasFocusedDocument bool
	openingWindow      bool
}

func New() *Text {
	p := &Text{}
	mygo.App.SetOpenFileExtensions(textExtension)
	mygo.App.OnOpenFiles(func(paths []string) {
		for _, path := range paths {
			if strings.EqualFold(filepath.Ext(path), "."+textExtension) {
				// Register the document handler before MyGo calls OnOpenFile for each path in this batch.
				p.loadDocuments(false)
				return
			}
		}
	})
	return p
}

func (p *Text) loadDocuments(openWindow bool) {
	p.documentsOnce.Do(func() {
		p.openingWindow = openWindow
		p.documents = mygo.NewDocuments(mygo.DocumentsOptions[string]{
			// MyGo keys the recovery directory by this name and extension.
			Types: []mygo.DocumentType{{Name: "Text", Extensions: []string{textExtension}}},
			Read: func(r io.Reader) (string, error) {
				data, err := io.ReadAll(r)
				return string(data), err
			},
			Write: func(w io.Writer, text string) error {
				_, err := io.WriteString(w, text)
				return err
			},
			Equal:      func(a, b string) bool { return a == b },
			Window:     p.documentWindow,
			NoUntitled: !openWindow,
		})
		if util.IsDarwin() {
			// The default menu was built before the document commands were registered.
			mygo.App.SetMenu(mygo.NewMenu([]*mygo.MenuItem{
				{Role: mygo.RoleAppMenu},
				{Role: mygo.RoleFileMenu},
				{Role: mygo.RoleEditMenu},
				{Role: mygo.RoleViewMenu},
				{Role: mygo.RoleWindowMenu},
			}))
		}
	})
}

func (p *Text) Manifest() plugin.Manifest {
	return plugin.Manifest{
		ID:               constants.TextPluginID,
		Name:             textLocales.Catalog.Say("textName", nil),
		Description:      textLocales.Catalog.Say("textDescription", nil),
		Priority:         constants.TextPriority,
		SettingsPriority: constants.TextSettingsPriority,
		SearchKeywords:   []string{"text", "txt", "note"},
		SearchByKeyword:  true,
	}
}

func (p *Text) Search(context.Context, plugin.SearchRequest) []plugin.Result {
	return []plugin.Result{{
		ID:        "open",
		UniqueKey: "open",
		PluginID:  constants.TextPluginID,
		Display: plugin.Display{
			Mode:  plugin.DisplayModeSingleLine,
			Title: textLocales.Catalog.Say("textName", nil),
			Icon:  plugin.DataIcon(textIcon),
		},
		Executable: true,
	}}
}

func (p *Text) Execute(ctx context.Context, _ plugin.ExecuteRequest) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	p.OpenWindow()
	return nil
}

func (p *Text) OpenWindow() {
	mygo.App.WhenReady(func() {
		p.loadDocuments(true)
		// The first launch waits for MyGo to restore a draft or open a blank document.
		if p.openingWindow {
			return
		}
		for _, doc := range slices.Backward(p.documents.Documents()) {
			window := doc.Window()
			if window != nil && !window.IsVisible() {
				window.Show()
				return
			}
		}
		p.documents.New()
	})
}

func (p *Text) documentWindow(doc *mygo.Document[string]) *mygo.Window {
	text := ui.NewSignal(doc.Content())
	// When opening a file directly, keep unrelated recovered drafts out of view.
	hideRecovered := doc.IsEdited() && !p.hasFocusedDocument && !p.openingWindow
	p.openingWindow = false
	window := mygo.NewWindow(mygo.WindowOptions{
		Width:           windowWidth,
		Height:          windowHeight,
		Hidden:          hideRecovered,
		BackgroundColor: style.WindowBackground,
		Content: style.View(func() {
			ui.TextArea(text).OnChange(func() { doc.Set(text.Peek()) }).
				Style(editorStyle).Label(textLocales.Catalog.Say("textName", nil)).AutoFocus()
		}),
	})
	if util.IsWindows() || util.IsLinux() {
		window.SetMenu(mygo.NewMenu([]*mygo.MenuItem{
			{Role: mygo.RoleFileMenu, Submenu: []*mygo.MenuItem{
				{Role: mygo.RoleNew}, {Role: mygo.RoleOpen}, {Role: mygo.RoleOpenRecent},
				mygo.Separator(),
				{Role: mygo.RoleSave}, {Role: mygo.RoleSaveAs}, {Role: mygo.RoleRevert},
				mygo.Separator(),
				{Role: mygo.RoleClose},
			}},
			{Role: mygo.RoleEditMenu},
		}))
	}
	window.OnFocus(func() { p.hasFocusedDocument = true })
	window.OnClose(func(event *mygo.CloseEvent) {
		state := doc.State()
		if !event.Quitting && state.Path == "" && state.Edited {
			// Keep the draft open for MyGo's recovery and quit handling.
			event.PreventDefault()
			window.Hide()
		}
	})
	doc.OnReload(func() {
		window.Update(func() { text.Set(doc.Content()) })
	})
	return window
}
