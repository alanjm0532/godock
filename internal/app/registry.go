package app

import (
	"context"
	"fmt"
	"sync"

	"github.com/alanjm0532/godock/pkg/plugin"
)

// Registry owns the plugins available to the running application.
type Registry struct {
	mu      sync.RWMutex
	plugins map[string]plugin.Plugin
	order   []string
}

func NewRegistry() *Registry {
	return &Registry{plugins: map[string]plugin.Plugin{}}
}

func (r *Registry) Register(p plugin.Plugin) error {
	if p == nil {
		return fmt.Errorf("cannot register a nil plugin")
	}
	manifest := p.Manifest()
	if manifest.ID == "" {
		return fmt.Errorf("plugin ID cannot be empty")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.plugins[manifest.ID]; exists {
		return fmt.Errorf("plugin %q is already registered", manifest.ID)
	}
	r.plugins[manifest.ID] = p
	r.order = append(r.order, manifest.ID)
	return nil
}

func (r *Registry) Plugins() []plugin.Plugin {
	r.mu.RLock()
	defer r.mu.RUnlock()
	plugins := make([]plugin.Plugin, 0, len(r.order))
	for _, id := range r.order {
		plugins = append(plugins, r.plugins[id])
	}
	return plugins
}

func (r *Registry) Execute(ctx context.Context, request plugin.ExecuteRequest) error {
	r.mu.RLock()
	p := r.plugins[request.Result.PluginID]
	r.mu.RUnlock()
	if p == nil {
		return fmt.Errorf("plugin %q is not registered", request.Result.PluginID)
	}
	return p.Execute(ctx, request)
}
