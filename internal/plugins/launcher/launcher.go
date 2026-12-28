// Package launcher provides the built-in installed-application plugin.
package launcher

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/alanjm0532/godock/internal/constants"
	launcherLocales "github.com/alanjm0532/godock/internal/plugins/launcher/locales"
	"github.com/alanjm0532/godock/internal/plugins/launcher/platform"
	"github.com/alanjm0532/godock/internal/util"
	"github.com/alanjm0532/godock/pkg/plugin"
	"github.com/egoist/mygo"
)

const cacheTTL = time.Minute

// Plugin searches installed applications and launches the selected one.
type launcherPayload struct {
	Path string
	Name string
	ID   string
}

type Launcher struct {
	mu        sync.Mutex
	appsCache *util.RefreshCache[[]mygo.InstalledApp]
	recent    []string
	saved     []string
	ticker    *time.Ticker
	done      chan struct{}
	wait      sync.WaitGroup
	save      func()
}

type launcherSettings struct {
	Recent []string `json:"recent"`
}

func New() *Launcher {
	return &Launcher{appsCache: util.NewRefreshCache[[]mygo.InstalledApp](cacheTTL)}
}

func (p *Launcher) Manifest() plugin.Manifest {
	return plugin.Manifest{
		ID:               constants.LauncherPluginID,
		Name:             launcherLocales.LauncherName(),
		Description:      launcherLocales.ApplicationLauncherDescription(),
		Priority:         constants.LauncherPriority,
		SettingsPriority: constants.LauncherSettingsPriority,
		SearchEmptyQuery: true,
	}
}

func (p *Launcher) Search(ctx context.Context, request plugin.SearchRequest) []plugin.Result {
	apps, err := p.installedApps(ctx)
	if err != nil {
		return nil
	}
	p.mu.Lock()
	recent := append([]string(nil), p.recent...)
	p.mu.Unlock()
	results := filter(apps, request.Query, recent)
	if request.Query == "" && len(results) > 10 {
		results = results[:10]
	}
	if request.Limit > 0 && len(results) > request.Limit {
		results = results[:request.Limit]
	}
	output := make([]plugin.Result, 0, len(results))
	for index, ranked := range results {
		output = append(output, toResult(ranked, index))
	}
	return output
}

func (p *Launcher) Execute(ctx context.Context, request plugin.ExecuteRequest) error {
	if err := ctx.Err(); err != nil {
		return err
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
	if err := mygo.Shell.LaunchApp(mygo.InstalledApp{Path: path, Name: name, ID: id}); err != nil {
		return err
	}
	p.recordRecent(path)
	return nil
}

func (p *Launcher) recordRecent(path string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	updated := []string{path}
	for _, recentPath := range p.recent {
		if recentPath != path {
			updated = append(updated, recentPath)
		}
	}
	if len(updated) > 10 {
		updated = updated[:10]
	}
	p.recent = updated
}

func (p *Launcher) LoadSettings(raw json.RawMessage) error {
	var settings launcherSettings
	if err := json.Unmarshal(raw, &settings); err != nil {
		return err
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.recent = append([]string(nil), settings.Recent...)
	if len(p.recent) > 10 {
		p.recent = p.recent[:10]
	}
	p.saved = append([]string(nil), p.recent...)
	return nil
}

func (p *Launcher) SettingsData() (any, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	recent := append([]string(nil), p.recent...)
	if len(recent) > 10 {
		recent = recent[:10]
	}
	return launcherSettings{Recent: recent}, nil
}

func (p *Launcher) StartSettingsTimer(save func()) {
	p.save = save
	ticker := time.NewTicker(time.Minute)
	done := make(chan struct{})
	p.ticker = ticker
	p.done = done
	p.wait.Go(func() {
		for {
			select {
			case <-ticker.C:
				p.saveIfChanged()
			case <-done:
				return
			}
		}
	})
}

func (p *Launcher) StopSettingsTimer() {
	if p.ticker == nil {
		return
	}
	p.ticker.Stop()
	close(p.done)
	p.wait.Wait()
	p.ticker = nil
	p.done = nil
	p.saveIfChanged()
}

func (p *Launcher) saveIfChanged() {
	p.mu.Lock()
	recent := append([]string(nil), p.recent...)
	saved := append([]string(nil), p.saved...)
	p.mu.Unlock()
	if slices.Equal(recent, saved) {
		return
	}
	p.save()
	p.mu.Lock()
	p.saved = recent
	p.mu.Unlock()
}

type rankedApp struct {
	app  mygo.InstalledApp
	rank int
}

func toResult(app rankedApp, index int) plugin.Result {
	return plugin.Result{
		ID:        app.app.Path,
		UniqueKey: app.app.Path,
		PluginID:  constants.LauncherPluginID,
		Display: plugin.Display{
			Title:    app.app.Name,
			Subtitle: platform.Location(app.app),
			Icon:     plugin.SystemIcon(app.app.Path),
		},
		Index:      index,
		Executable: true,
		Payload: launcherPayload{
			Path: app.app.Path,
			Name: app.app.Name,
			ID:   app.app.ID,
		},
	}
}

func (p *Launcher) installedApps(ctx context.Context) ([]mygo.InstalledApp, error) {
	apps, err := p.appsCache.Get(ctx, mygo.Shell.InstalledApps)
	if err != nil {
		return nil, err
	}
	return append([]mygo.InstalledApp(nil), apps...), nil
}
