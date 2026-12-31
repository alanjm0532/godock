// Package jsonformatter provides a JSON formatter and compacting editor.
package jsonformatter

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"sync"

	"github.com/alanjm0532/godock/internal/constants"
	jsonLocales "github.com/alanjm0532/godock/internal/plugins/jsonformatter/locales"
	appstyle "github.com/alanjm0532/godock/internal/style"
	"github.com/alanjm0532/godock/pkg/plugin"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

const (
	windowWidth  = 1000
	windowHeight = 700
)

type jsonPayload struct {
	Text string
}

// JSONFormatter opens valid JSON in a native code editor with formatting actions.
type JSONFormatter struct {
	mu     sync.Mutex
	win    *mygo.Window
	state  *editor.State
	buffer *editor.Buffer
}

func New() *JSONFormatter {
	return &JSONFormatter{}
}

func (p *JSONFormatter) Manifest() plugin.Manifest {
	return plugin.Manifest{
		ID:               constants.JSONFormatterPluginID,
		Name:             jsonLocales.JSONName(),
		Description:      jsonLocales.JSONDescription(),
		Priority:         constants.JSONFormatterPriority,
		SettingsPriority: constants.JSONFormatterSettingsPriority,
		SearchKeywords:   []string{"json"},
	}
}

func (p *JSONFormatter) Search(ctx context.Context, request plugin.SearchRequest) []plugin.Result {
	formatted, err := formatJSON(request.Query)
	if err != nil {
		if request.KeywordMatch {
			return p.result(request.Query, "{}")
		}
		return nil
	}
	return p.result(request.Query, formatted)
}

func (p *JSONFormatter) result(query, text string) []plugin.Result {
	return []plugin.Result{{
		ID:        query,
		UniqueKey: query,
		PluginID:  constants.JSONFormatterPluginID,
		Display: plugin.Display{
			Mode:     plugin.DisplayModeSingleLine,
			Title:    jsonLocales.FormatJSON(),
			Subtitle: query,
			Icon:     icon(),
		},
		Index:      0,
		Executable: true,
		Payload:    jsonPayload{Text: text},
	}}
}

func (p *JSONFormatter) Execute(ctx context.Context, request plugin.ExecuteRequest) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	payload, ok := plugin.PayloadAs[jsonPayload](request.Result)
	if !ok {
		return fmt.Errorf("json formatter result has invalid payload")
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.open(payload.Text)
	return nil
}

func (p *JSONFormatter) OpenWindow() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.buffer == nil {
		p.open("{}")
		return
	}
	p.showWindow()
}

func (p *JSONFormatter) open(text string) {
	if p.buffer == nil {
		p.buffer = editor.NewBuffer(text)
		p.buffer.SetLanguage(editor.LanguageNamed("json"))
		p.state = &editor.State{
			Buffer:        p.buffer,
			Theme:         jsonEditorTheme(),
			BracketColors: true,
		}
	} else {
		p.buffer.Set(text)
	}
	p.showWindow()
}

func (p *JSONFormatter) showWindow() {
	if p.win == nil {
		p.win = mygo.NewWindow(mygo.WindowOptions{
			Title:           jsonLocales.JSONViewerTitle(),
			Width:           windowWidth,
			Height:          windowHeight,
			BackgroundColor: appstyle.WindowBackground,
			Content:         appstyle.View(p.view),
		})
		p.win.OnClose(func(e *mygo.CloseEvent) {
			if e.Quitting {
				return
			}
			e.PreventDefault()
			p.win.Hide()
		})
	}
	p.win.Show()
}

func (p *JSONFormatter) view() {
	ui.Column().Style(jsonPageStyle).Children(func() {
		ui.Box().Style(jsonEditorBoxStyle).Children(func() {
			editor.View(p.state).Style(jsonEditorStyle).Label(jsonLocales.JSONEditorLabel()).Focus()
		})
		ui.Row().Style(jsonToolbarStyle).Children(func() {
			ui.Button(jsonLocales.Reformat()).Style(jsonButtonStyle).OnClick(p.reformat)
			ui.Button(jsonLocales.Catalog.Say("escapeJSON", nil)).Style(jsonButtonStyle).OnClick(p.escape)
			ui.Button(jsonLocales.Catalog.Say("unescapeJSON", nil)).Style(jsonButtonStyle).OnClick(p.unescape)
			ui.Button(jsonLocales.CollapseAll()).Style(jsonButtonStyle).OnClick(func() { p.state.Run(editor.FoldAll) })
			ui.Button(jsonLocales.ExpandAll()).Style(jsonButtonStyle).OnClick(func() { p.state.Run(editor.UnfoldAll) })
			ui.Box().Style(jsonToolbarSpacerStyle)
			ui.Button(jsonLocales.CopyCompact()).Style(jsonButtonStyle).OnClick(func() { p.copy(false) })
			ui.Button(jsonLocales.CopyEscaped()).Style(jsonButtonStyle).OnClick(func() { p.copy(true) })
		})
	})
}

func (p *JSONFormatter) reformat() {
	formatted, err := formatJSON(unescapeJSON(p.buffer.String()))
	if err != nil {
		ui.Current().Toast(jsonLocales.InvalidJSON())
		return
	}
	p.buffer.Set(formatted)
}

func (p *JSONFormatter) escape() {
	escaped, err := escapeJSON(p.buffer.String())
	if err != nil {
		ui.Current().Toast(jsonLocales.InvalidJSON())
		return
	}
	p.buffer.Set(escaped)
}

func (p *JSONFormatter) unescape() {
	p.buffer.Set(unescapeJSON(p.buffer.String()))
}

func (p *JSONFormatter) copy(escaped bool) {
	compact, err := compactJSON(p.buffer.String())
	if err != nil {
		ui.Current().Toast(jsonLocales.InvalidJSON())
		return
	}
	if escaped {
		compact = escapeJSONText(compact)
	}
	mygo.Clipboard.WriteText(compact)
	ui.Current().Toast(jsonLocales.Copied())
}

func escapeJSON(input string) (string, error) {
	compact, err := compactJSON(input)
	if err != nil {
		return "", err
	}
	return escapeJSONText(compact), nil
}

func escapeJSONText(input string) string {
	return strings.NewReplacer("\\", "\\\\", "\"", "\\\"").Replace(input)
}

func unescapeJSON(input string) string {
	return strings.NewReplacer("\\\"", "\"", "\\\\", "\\").Replace(input)
}

func formatJSON(input string) (string, error) {
	value, err := decodeJSON(input)
	if err != nil {
		return "", err
	}
	formatted, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return "", err
	}
	return string(formatted), nil
}

func compactJSON(input string) (string, error) {
	value, err := decodeJSON(input)
	if err != nil {
		return "", err
	}
	compact, err := json.Marshal(value)
	if err != nil {
		return "", err
	}
	return string(compact), nil
}

func decodeJSON(input string) (any, error) {
	decoder := json.NewDecoder(strings.NewReader(input))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return nil, err
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		if err == nil {
			return nil, fmt.Errorf("multiple JSON values")
		}
		return nil, err
	}
	return value, nil
}
