// Package jsonformatter provides a JSON formatter and compacting editor.
package jsonformatter

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"sync"

	jsonLocales "github.com/alanjm0532/godock/internal/plugins/jsonformatter/locales"
	"github.com/alanjm0532/godock/pkg/plugin"
	"github.com/egoist/mygo"
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

const (
	manifestPriority = 180
	resultScore      = 1000
	windowWidth      = 1000
	windowHeight     = 700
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
		ID:               "jsonformatter",
		Name:             jsonLocales.JSONName(),
		Version:          "1.0.0",
		Description:      jsonLocales.JSONDescription(),
		Priority:         manifestPriority,
		SearchEmptyQuery: false,
	}
}

func (p *JSONFormatter) Search(ctx context.Context, request plugin.SearchRequest) []plugin.Result {
	query := strings.TrimSpace(request.Query)
	if query == "json" {
		return p.result(query, "{}")
	}
	formatted, err := formatJSON(query)
	if err != nil {
		return nil
	}
	return p.result(query, formatted)
}

func (p *JSONFormatter) result(query, text string) []plugin.Result {
	return []plugin.Result{{
		ID:        query,
		UniqueKey: query,
		PluginID:  "jsonformatter",
		Display: plugin.Display{
			Mode:     plugin.DisplayModeSingleLine,
			Title:    jsonLocales.FormatJSON(),
			Subtitle: query,
			Icon:     icon(),
		},
		Score:      plugin.ScoreWithPriority(resultScore, p.Manifest().Priority),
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
			BackgroundColor: "#ffffff",
			Content:         ui.View(p.view),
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

func jsonEditorTheme() *editor.Theme {
	theme := editor.DefaultTheme(ui.LightTheme())
	theme.Tokens[editor.TokenProperty].Color = mygostyle.Hex("#c00000")
	theme.Tokens[editor.TokenString].Color = mygostyle.Hex("#005cc5")
	theme.Tokens[editor.TokenEscape].Color = mygostyle.Hex("#005cc5")
	theme.Tokens[editor.TokenNumber].Color = mygostyle.Hex("#009c62")
	theme.Tokens[editor.TokenConstant].Color = mygostyle.Hex("#005cc5")
	theme.Tokens[editor.TokenOperator].Color = mygostyle.Hex("#303030")
	theme.Tokens[editor.TokenPunctuation].Color = mygostyle.Hex("#303030")
	theme.Tokens[editor.TokenComment].Color = mygostyle.Hex("#9ca3af")
	theme.Brackets = [4]mygostyle.Color{
		mygostyle.Hex("#303030"),
		mygostyle.Hex("#005cc5"),
		mygostyle.Hex("#009c62"),
		mygostyle.Hex("#c00000"),
	}
	return theme
}

func (p *JSONFormatter) view() {
	ui.Column().Style(jsonPageStyle).Children(func() {
		ui.Box().Style(jsonEditorBoxStyle).Children(func() {
			editor.View(p.state).Style(jsonEditorStyle).Label(jsonLocales.JSONEditorLabel()).Focus()
		})
		ui.Row().Style(jsonToolbarStyle).Children(func() {
			ui.Button(jsonLocales.Reformat()).Style(jsonButtonStyle).OnClick(p.reformat)
			ui.Button(jsonLocales.CollapseAll()).Style(jsonButtonStyle).OnClick(func() { p.state.Run(editor.FoldAll) })
			ui.Button(jsonLocales.ExpandAll()).Style(jsonButtonStyle).OnClick(func() { p.state.Run(editor.UnfoldAll) })
			ui.Box().Style(jsonToolbarSpacerStyle)
			ui.Button(jsonLocales.CopyCompact()).Style(jsonButtonStyle).OnClick(func() { p.copy(false) })
			ui.Button(jsonLocales.CopyEscaped()).Style(jsonButtonStyle).OnClick(func() { p.copy(true) })
		})
	})
}

func (p *JSONFormatter) reformat() {
	formatted, err := formatJSON(p.buffer.String())
	if err != nil {
		ui.Current().Toast(jsonLocales.InvalidJSON())
		return
	}
	p.buffer.Set(formatted)
}

func (p *JSONFormatter) copy(escaped bool) {
	compact, err := compactJSON(p.buffer.String())
	if err != nil {
		ui.Current().Toast(jsonLocales.InvalidJSON())
		return
	}
	if escaped {
		compact = strings.NewReplacer("\\", "\\\\", "\"", "\\\"").Replace(compact)
	}
	mygo.Clipboard.WriteText(compact)
	ui.Current().Toast(jsonLocales.Copied())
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
