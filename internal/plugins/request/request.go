// Package request opens an editable HTTP request from a cURL command.
package request

import (
	"context"
	_ "embed"
	"errors"
	"strings"

	"github.com/alanjm0532/godock/internal/plugins/request/locales"
	"github.com/alanjm0532/godock/internal/style"
	"github.com/alanjm0532/godock/pkg/plugin"
	"github.com/egoist/mygo"
)

const pluginID = "request"

//go:embed assets/request.png
var icon []byte

type Request struct{}

func New() *Request { return &Request{} }

func message(key string) string { return locales.Catalog.Say(key, nil) }

func (*Request) Manifest() plugin.Manifest {
	return plugin.Manifest{
		ID: pluginID, Name: message("name"), Version: "1.0.0",
		Description: message("description"), Priority: 175, SettingsPriority: 450,
	}
}

func (*Request) Search(ctx context.Context, req plugin.SearchRequest) []plugin.Result {
	query := strings.TrimSpace(req.Query)
	if ctx.Err() != nil || (!strings.EqualFold(query, "curl") && !isCurl(query)) {
		return nil
	}
	return []plugin.Result{{
		ID: "open", UniqueKey: req.RequestID.String(),
		PluginID: pluginID, Executable: true, Payload: query,
		Display: plugin.Display{
			Mode:  plugin.DisplayModeSingleLine,
			Title: message("name"),
			Icon:  plugin.DataIcon(icon),
		},
	}}
}

func (p *Request) Execute(ctx context.Context, req plugin.ExecuteRequest) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	query, ok := plugin.PayloadAs[string](req.Result)
	if !ok {
		return errors.New("invalid request payload")
	}
	if strings.EqualFold(query, "curl") {
		p.OpenWindow()
		return nil
	}
	d, ok := parseCurl(query)
	if !ok {
		return errors.New(message("invalidCurl"))
	}
	openWindow(d)
	return nil
}

func (*Request) OpenWindow() { openWindow(draft{method: "GET"}) }

func openWindow(d draft) {
	mygo.App.WhenReady(func() {
		win := mygo.NewWindow(mygo.WindowOptions{
			Title: message("name"),
			Width: windowWidth, Height: windowHeight,
			MinWidth: minWindowWidth, MinHeight: minWindowHeight,
			BackgroundColor: style.WindowBackground,
			Content:         style.View(func() { newWorkspace(d).view() }),
		})
		win.Show()
	})
}
