// Package diff provides a built-in text comparison entity.
package diff

import (
	"context"
	"fmt"
	"sync"

	"github.com/alanjm0532/godock/internal/app/entity"
	"github.com/alanjm0532/godock/internal/constants"
	appstyle "github.com/alanjm0532/godock/internal/style"
	diffLocales "github.com/alanjm0532/godock/locales"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

type Diff struct {
	mu    sync.Mutex
	win   *mygo.Window
	state *editor.DiffState
}

func New() *Diff {
	oldBuffer := editor.NewBuffer(diffLocales.DiffInitialOriginal())
	newBuffer := editor.NewBuffer(diffLocales.DiffInitialCompare())
	return &Diff{
		state: &editor.DiffState{
			Old:              oldBuffer,
			New:              newBuffer,
			Layout:           editor.DiffSplit,
			Editable:         true,
			EditableOriginal: true,
			Inline:           editor.DiffInlineWord,
			HunkActions:      true,
			NoCaretFind:      true,
		},
	}
}

func (p *Diff) Manifest() entity.Manifest {
	return entity.Manifest{
		ID:               constants.DiffPluginID,
		Name:             diffLocales.DiffName(),
		Description:      diffLocales.DiffDescription(),
		Priority:         constants.DiffPriority,
		SettingsPriority: constants.DiffSettingsPriority,
		SearchKeywords:   []string{"diff", "df", "di"},
		SearchByKeyword:  true,
	}
}

func (p *Diff) Search(ctx context.Context, request entity.SearchRequest) []entity.Result {
	return []entity.Result{{
		ID:        "open",
		UniqueKey: "open",
		PluginID:  constants.DiffPluginID,
		Display: entity.Display{
			Mode:  entity.DisplayModeSingleLine,
			Title: diffLocales.DiffName(),
			Icon:  icon(),
		},
		Index:      0,
		Executable: true,
	}}
}

func (p *Diff) Execute(ctx context.Context, request entity.ExecuteRequest) error {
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

func (p *Diff) view() {
	ui.Column().Style(diffPageStyle).Children(func() {
		ui.Row().Style(diffLabelsStyle).Children(func() {
			ui.Text(diffLocales.DiffOriginal()).Style(diffLabelStyle)
			ui.Text(diffLocales.DiffCompare()).Style(diffLabelStyle)
		})
		editor.DiffView(p.state).Style(diffViewerStyle).Label(diffLocales.DiffViewerLabel())
		ui.Text(func() string {
			added, deleted := p.state.Stats()
			return fmt.Sprintf("+%d −%d · %s", added, deleted, diffLocales.DiffEditHint())
		}).Style(diffStatusStyle)
	})
}
