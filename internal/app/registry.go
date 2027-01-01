package app

import (
	"context"
	"fmt"
	"sync"

	"github.com/alanjm0532/godock/internal/app/entity"
)

// Registry owns the plugins available to the running application.
type Registry struct {
	mu      sync.RWMutex
	plugins map[string]entity.Plugin
	enabled map[string]bool
	order   []string
}

func NewRegistry() *Registry {
	return &Registry{plugins: map[string]entity.Plugin{}, enabled: map[string]bool{}}
}

func (r *Registry) Register(p entity.Plugin) error {
	if p == nil {
		return fmt.Errorf("cannot register a nil entity")
	}
	manifest := p.Manifest()
	if manifest.ID == "" {
		return fmt.Errorf("entity ID cannot be empty")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.plugins[manifest.ID]; exists {
		return fmt.Errorf("entity %q is already registered", manifest.ID)
	}
	r.plugins[manifest.ID] = p
	r.enabled[manifest.ID] = !manifest.DisabledByDefault
	r.order = append(r.order, manifest.ID)
	return nil
}

func (r *Registry) Plugins() []entity.Plugin {
	r.mu.RLock()
	defer r.mu.RUnlock()
	plugins := make([]entity.Plugin, 0, len(r.order))
	for _, id := range r.order {
		plugins = append(plugins, r.plugins[id])
	}
	return plugins
}

// EnabledPlugins returns the registered plugins that are currently enabled.
func (r *Registry) EnabledPlugins() []entity.Plugin {
	r.mu.RLock()
	defer r.mu.RUnlock()
	plugins := make([]entity.Plugin, 0, len(r.order))
	for _, id := range r.order {
		if r.enabled[id] {
			plugins = append(plugins, r.plugins[id])
		}
	}
	return plugins
}

// IsEnabled reports whether a registered entity is enabled.
func (r *Registry) IsEnabled(id string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.enabled[id]
}

// SetEnabled changes whether a registered entity participates in searches.
func (r *Registry) SetEnabled(id string, enabled bool) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.plugins[id]; !ok {
		return false
	}
	r.enabled[id] = enabled
	return true
}

func (r *Registry) Execute(ctx context.Context, request entity.ExecuteRequest) error {
	r.mu.RLock()
	p := r.plugins[request.Result.PluginID]
	r.mu.RUnlock()
	if p == nil {
		return fmt.Errorf("entity %q is not registered", request.Result.PluginID)
	}
	return p.Execute(ctx, request)
}
