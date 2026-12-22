// Package launcher provides the built-in installed-application plugin.
package launcher

import (
	"context"
	"fmt"
	"sync"
	"time"

	launcherLocales "github.com/alanjm0532/godock/internal/plugins/launcher/locales"
	"github.com/alanjm0532/godock/pkg/plugin"
	"github.com/egoist/mygo"
)

const cacheTTL = 30 * time.Second

// Plugin searches installed applications and launches the selected one.
type launcherPayload struct {
	Path string
	Name string
	ID   string
}

type Launcher struct {
	mu       sync.Mutex
	apps     []mygo.InstalledApp
	loadedAt time.Time
	loading  chan struct{}
}

func New() *Launcher { return &Launcher{} }

func (p *Launcher) Manifest() plugin.Manifest {
	return plugin.Manifest{
		ID:               "launcher",
		Name:             launcherLocales.LauncherName(),
		Version:          "1.0.0",
		Description:      launcherLocales.ApplicationLauncherDescription(),
		Priority:         100,
		Enabled:          true,
		SearchEmptyQuery: true,
	}
}

func (p *Launcher) Search(ctx context.Context, request plugin.SearchRequest) []plugin.Result {
	apps, err := p.installedApps(ctx)
	if err != nil {
		return nil
	}
	results := filter(apps, request.Query)
	if request.Limit > 0 && len(results) > request.Limit {
		results = results[:request.Limit]
	}
	priority := p.Manifest().Priority
	output := make([]plugin.Result, 0, len(results))
	for _, ranked := range results {
		output = append(output, toResult(ranked, priority))
	}
	return output
}

func (p *Launcher) Execute(ctx context.Context, request plugin.ExecuteRequest) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if request.ActionID != "open" {
		return fmt.Errorf("unknown action %q", request.ActionID)
	}
	payload, ok := plugin.PayloadAs[launcherPayload](request.Result)
	if !ok {
		return fmt.Errorf("application result has invalid payload")
	}
	path := payload.Path
	if path == "" {
		return fmt.Errorf("application result has no path")
	}
	name := payload.Name
	id := payload.ID
	return mygo.Shell.LaunchApp(mygo.InstalledApp{Path: path, Name: name, ID: id})
}

type rankedApp struct {
	app  mygo.InstalledApp
	rank int
}

func toResult(app rankedApp, priority int) plugin.Result {
	return plugin.Result{
		ID:        app.app.Path,
		UniqueKey: app.app.Path,
		PluginID:  "launcher",
		Display: plugin.Display{
			Title:    app.app.Name,
			Subtitle: where(app.app),
			Icon:     plugin.SystemIcon(app.app.Path),
		},
		Score:  plugin.ScoreWithPriority(1-float64(app.rank)*0.2, priority),
		Action: plugin.Action{ID: "open", Title: launcherLocales.ApplicationOpen()},
		Payload: launcherPayload{
			Path: app.app.Path,
			Name: app.app.Name,
			ID:   app.app.ID,
		},
	}
}

func (p *Launcher) installedApps(ctx context.Context) ([]mygo.InstalledApp, error) {
	p.mu.Lock()
	if time.Since(p.loadedAt) < cacheTTL && p.apps != nil {
		apps := append([]mygo.InstalledApp(nil), p.apps...)
		p.mu.Unlock()
		return apps, nil
	}
	if p.loading != nil {
		done := p.loading
		p.mu.Unlock()
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-done:
			return p.installedApps(ctx)
		}
	}
	p.loading = make(chan struct{})
	done := p.loading
	p.mu.Unlock()

	apps, err := mygo.Shell.InstalledApps()
	p.mu.Lock()
	if err == nil {
		p.apps = append([]mygo.InstalledApp(nil), apps...)
		p.loadedAt = time.Now()
	}
	p.loading = nil
	close(done)
	p.mu.Unlock()
	return apps, err
}
