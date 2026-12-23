// Package diff provides a built-in text comparison plugin.
package diff

import (
	"context"
	"fmt"
	"strings"
	"sync"

	diffLocales "github.com/alanjm0532/godock/internal/plugins/diff/locales"
	"github.com/alanjm0532/godock/pkg/plugin"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

const (
	manifestPriority = 100
	resultScore      = 1000
)

var searchKeywords = map[string]struct{}{
	"di":   {},
	"df":   {},
	"dif":  {},
	"diff": {},
}

type Diff struct {
	mu    sync.Mutex
	win   *mygo.Window
	state *editor.DiffState
	left  *editor.State
	right *editor.State
}

func New() *Diff {
	oldBuffer := editor.NewBuffer(diffLocales.InitialOriginal())
	newBuffer := editor.NewBuffer(diffLocales.InitialCompare())
	theme := editor.DefaultTheme(ui.LightTheme())
	return &Diff{
		state: &editor.DiffState{Old: oldBuffer, New: newBuffer},
		left: &editor.State{
			Buffer:       oldBuffer,
			DiffBase:     newBuffer,
			ReadOnly:     false,
			ChangeColumn: true,
			Theme:        theme,
		},
		right: &editor.State{
			Buffer:       newBuffer,
			DiffBase:     oldBuffer,
			ReadOnly:     false,
			ChangeColumn: true,
			Theme:        theme,
		},
	}
}

func (p *Diff) Manifest() plugin.Manifest {
	return plugin.Manifest{
		ID:               "diff",
		Name:             diffLocales.DiffName(),
		Version:          "1.0.0",
		Description:      diffLocales.DiffDescription(),
		Priority:         manifestPriority,
		SearchEmptyQuery: false,
	}
}

func (p *Diff) Search(ctx context.Context, request plugin.SearchRequest) []plugin.Result {
	query := strings.ToLower(request.Query)
	if _, ok := searchKeywords[query]; !ok && query != strings.ToLower(diffLocales.DiffName()) {
		return nil
	}
	return []plugin.Result{{
		ID:        "open",
		UniqueKey: "open",
		PluginID:  "diff",
		Display: plugin.Display{
			Mode:  plugin.DisplayModeSingleLine,
			Title: diffLocales.DiffName(),
			Icon:  icon(),
		},
		Score:      plugin.ScoreWithPriority(resultScore, p.Manifest().Priority),
		Executable: true,
	}}
}

func (p *Diff) Execute(ctx context.Context, request plugin.ExecuteRequest) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.openWindow()
	return nil
}

func (p *Diff) OpenWindow() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.openWindow()
}

func (p *Diff) openWindow() {
	if p.win == nil {
		p.win = mygo.NewWindow(mygo.WindowOptions{
			Title:           diffLocales.DiffViewerTitle(),
			Width:           diffWindowWidth,
			Height:          diffWindowHeight,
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

func (p *Diff) view() {
	ui.Column().Style(diffPageStyle).Children(func() {
		ui.Row().Style(diffEditorsStyle).Children(func() {
			ui.Column().Style(diffPaneStyle).Children(func() {
				ui.Text(diffLocales.Original()).Style(diffLabelStyle)
				editor.View(p.left).Style(diffEditorStyle).Label(diffLocales.Original()).Focus()
			})
			ui.Column().Style(diffPaneStyle).Children(func() {
				ui.Text(diffLocales.Compare()).Style(diffLabelStyle)
				editor.View(p.right).Style(diffEditorStyle).Label(diffLocales.Compare()).Focus()
			})
		})
		ui.Text(func() string {
			added, deleted := p.state.Stats()
			return fmt.Sprintf("+%d −%d · %s", added, deleted, diffLocales.EditHint())
		}).Style(diffStatusStyle)
	})
}
