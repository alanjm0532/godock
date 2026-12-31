// Package text provides a plain text editor backed by MyGo Documents.
package text

import (
	"context"
	_ "embed"
	"io"
	"slices"

	"github.com/alanjm0532/godock/internal/constants"
	textLocales "github.com/alanjm0532/godock/internal/plugins/text/locales"
	"github.com/alanjm0532/godock/internal/style"
	"github.com/alanjm0532/godock/pkg/plugin"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

//go:embed assets/text.png
var textIcon []byte

type Text struct {
	documents *mygo.Documents[string]
}

func New() *Text {
	return &Text{
		documents: mygo.NewDocuments(mygo.DocumentsOptions[string]{
			// MyGo keys the recovery directory by this name and extension.
			Types: []mygo.DocumentType{{Name: "Text", Extensions: []string{"txt"}}},
			Read: func(r io.Reader) (string, error) {
				data, err := io.ReadAll(r)
				return string(data), err
			},
			Write: func(w io.Writer, text string) error {
				_, err := io.WriteString(w, text)
				return err
			},
			Equal:      func(a, b string) bool { return a == b },
			Window:     documentWindow,
			NoUntitled: true,
		}),
	}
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
		for _, doc := range slices.Backward(p.documents.Documents()) {
			window := doc.Window()
			if doc.Path() == "" && window != nil && !window.IsVisible() {
				window.Show()
				return
			}
		}
		p.documents.New()
	})
}

func documentWindow(doc *mygo.Document[string]) *mygo.Window {
	text := ui.NewSignal(doc.Content())
	window := mygo.NewWindow(mygo.WindowOptions{
		Width:           windowWidth,
		Height:          windowHeight,
		BackgroundColor: style.WindowBackground,
		Content: style.View(func() {
			ui.TextArea(text).OnChange(func() { doc.Set(text.Peek()) }).
				Style(editorStyle).Label(textLocales.Catalog.Say("textName", nil)).AutoFocus()
		}),
	})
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
