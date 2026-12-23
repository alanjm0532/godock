// Package launcher provides the built-in installed-application plugin.
package launcher

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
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
	recent   []string
	saved    []string
	loadedAt time.Time
	loading  chan struct{}
	ticker   *time.Ticker
	done     chan struct{}
	wait     sync.WaitGroup
	save     func()
}

type launcherSettings struct {
	Recent []string `json:"recent"`
}

func New() *Launcher { return &Launcher{} }

func (p *Launcher) Manifest() plugin.Manifest {
	return plugin.Manifest{
		ID:               "launcher",
		Name:             launcherLocales.LauncherName(),
		Version:          "1.0.0",
		Description:      launcherLocales.ApplicationLauncherDescription(),
		Priority:         100,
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
	p.wait.Add(1)
	go func() {
		defer p.wait.Done()
		for {
			select {
			case <-ticker.C:
				p.saveIfChanged()
			case <-done:
				return
			}
		}
	}()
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
		Score:      plugin.ScoreWithPriority(1-float64(app.rank)*0.2, priority),
		Executable: true,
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
