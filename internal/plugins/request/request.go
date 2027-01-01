// Package request opens an editable HTTP request from a cURL command.
package request

import (
	"context"
	_ "embed"
	"errors"
	"strings"

	"github.com/alanjm0532/godock/internal/app/entity"
	"github.com/alanjm0532/godock/internal/constants"
	"github.com/alanjm0532/godock/internal/style"
	"github.com/alanjm0532/godock/locales"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

//go:embed assets/request.png
var icon []byte

type Request struct {
	win           *mygo.Window
	tabs          *ui.Signal[[]*workspace]
	selected      *ui.Signal[int]
	writeSettings func(any) error
	lastSaved     []string
	saveDone      chan struct{}
	closed        bool
}

func New() *Request {
	return &Request{
		tabs:     ui.NewSignalFunc[[]*workspace](nil, nil),
		selected: ui.NewSignal(-1),
	}
}

func (*Request) Manifest() entity.Manifest {
	return entity.Manifest{
		ID: constants.RequestPluginID, Name: locales.RequestName(),
		Description: locales.RequestDescription(), Priority: constants.RequestPriority, SettingsPriority: constants.RequestSettingsPriority,
		SearchPrefixes: []string{"curl"}, SearchByKeyword: true,
	}
}

func (*Request) Search(ctx context.Context, req entity.SearchRequest) []entity.Result {
	query := "curl"
	if req.SearchPrefixMatch {
		query = req.Query
	}
	return []entity.Result{{
		ID: "open", UniqueKey: req.RequestID.String(),
		PluginID: constants.RequestPluginID, Executable: true, Payload: query,
		Display: entity.Display{
			Mode:  entity.DisplayModeSingleLine,
			Title: locales.RequestName(),
			Icon:  entity.DataIcon(icon),
		},
	}}
}

func (p *Request) Execute(ctx context.Context, req entity.ExecuteRequest) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	query, ok := entity.PayloadAs[string](req.Result)
	if !ok {
		return errors.New("invalid request payload")
	}
	if strings.EqualFold(query, "curl") {
		p.OpenWindow()
		return nil
	}
	d, ok := parseCurl(query)
	if !ok {
		p.openWindow(nil, true)
		return nil
	}
	p.openWindow(&d, false)
	return nil
}

func (p *Request) OpenWindow() { p.openWindow(nil, false) }

func (p *Request) openWindow(d *draft, invalidCurl bool) {
	mygo.App.WhenReady(func() {
		if p.closed {
			return
		}
		if p.win == nil {
			p.win = mygo.NewWindow(mygo.WindowOptions{
				Title: locales.RequestName(), Width: windowWidth, Height: windowHeight,
				MinWidth: minWindowWidth, MinHeight: minWindowHeight,
				BackgroundColor: style.WindowBackground,
				Content:         style.View(p.view),
			})
			p.win.OnClose(func(e *mygo.CloseEvent) {
				if !e.Quitting {
					e.PreventDefault()
					p.win.Hide()
				}
			})
		}
		p.win.Update(func() {
			if p.closed {
				return
			}
			if d != nil {
				p.addTab(*d)
			} else if len(p.tabs.Peek()) == 0 {
				p.newTab()
			}
			if invalidCurl {
				ui.Current().Toast(locales.RequestInvalidCurl())
			}
		})
		p.win.Show()
	})
}

func (p *Request) Close() {
	p.closed = true
	for _, w := range p.tabs.Peek() {
		w.cancelRequest()
	}
	if p.saveDone != nil {
		<-p.saveDone
	}
	if p.win != nil {
		p.win.Destroy()
		p.win = nil
	}
}
