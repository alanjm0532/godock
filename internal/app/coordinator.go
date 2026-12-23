package app

import (
	"cmp"
	"context"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/alanjm0532/godock/pkg/plugin"
	"github.com/google/uuid"
)

const inputDebounceDelay = 150 * time.Millisecond

type pluginInfo struct {
	plugin   plugin.Plugin
	manifest plugin.Manifest
}

// Coordinator runs all registered plugins for a query, then publishes one
// complete, sorted result list.
type Coordinator struct {
	mu        sync.Mutex
	plugins   []pluginInfo
	cancel    context.CancelFunc
	debounce  *time.Timer
	query     string
	requestID uuid.UUID
	publish   func([]plugin.Result)
}

func NewCoordinator(plugins []plugin.Plugin, publish func([]plugin.Result)) *Coordinator {
	return &Coordinator{plugins: pluginInfos(plugins), publish: publish}
}

func pluginInfos(plugins []plugin.Plugin) []pluginInfo {
	infos := make([]pluginInfo, 0, len(plugins))
	for _, p := range plugins {
		if p == nil {
			continue
		}
		infos = append(infos, pluginInfo{plugin: p, manifest: p.Manifest()})
	}
	return infos
}

// SetPlugins replaces the plugins used by future searches and refreshes the
// current query so a settings change takes effect immediately.
func (c *Coordinator) SetPlugins(plugins []plugin.Plugin) {
	c.mu.Lock()
	c.plugins = pluginInfos(plugins)
	query := c.query
	c.mu.Unlock()
	c.Search(query)
}

// QueryChanged schedules a search after the input has been idle for 100ms.
func (c *Coordinator) QueryChanged(query string) {
	c.mu.Lock()
	c.query = query
	if c.debounce != nil {
		c.debounce.Stop()
	}
	if c.cancel != nil {
		c.cancel()
	}
	requestID := uuid.New()
	c.requestID = requestID
	c.debounce = time.AfterFunc(inputDebounceDelay, func() {
		c.search(query, requestID)
	})
	c.mu.Unlock()
}

// Search starts a search immediately. It is used when the window opens or
// when a non-input event, such as a language change, needs a fresh search.
func (c *Coordinator) Search(query string) {
	c.mu.Lock()
	requestID := uuid.New()
	c.requestID = requestID
	c.mu.Unlock()
	c.search(query, requestID)
}

func (c *Coordinator) search(query string, requestID uuid.UUID) {
	c.mu.Lock()
	if c.requestID != requestID {
		c.mu.Unlock()
		return
	}
	if c.debounce != nil {
		c.debounce.Stop()
		c.debounce = nil
	}
	if c.cancel != nil {
		c.cancel()
	}
	plugins := c.plugins
	ctx, cancel := context.WithCancel(context.Background())
	c.query = query
	c.cancel = cancel
	c.mu.Unlock()

	results := make([][]plugin.Result, len(plugins))
	request := plugin.SearchRequest{
		Query:     strings.TrimSpace(query),
		RequestID: requestID,
		Limit:     100,
	}
	var waitGroup sync.WaitGroup
	for i, info := range plugins {
		if request.Query == "" && !info.manifest.SearchEmptyQuery {
			continue
		}
		waitGroup.Add(1)
		go func(i int, info pluginInfo) {
			defer waitGroup.Done()
			results[i] = info.plugin.Search(ctx, request)
		}(i, info)
	}
	waitGroup.Wait()

	if ctx.Err() != nil {
		return
	}

	all := make([]plugin.Result, 0)
	priorities := make(map[string]int, len(plugins))
	for i, pluginResults := range results {
		priorities[plugins[i].manifest.ID] = plugins[i].manifest.Priority
		for _, result := range pluginResults {
			if result.UniqueKey == "" {
				continue
			}
			result.PluginID = plugins[i].manifest.ID
			all = append(all, result)
		}
	}
	slices.SortStableFunc(all, func(a, b plugin.Result) int {
		if indexOrder := cmp.Compare(a.Index, b.Index); indexOrder != 0 {
			return indexOrder
		}
		return cmp.Compare(priorities[b.PluginID], priorities[a.PluginID])
	})

	c.mu.Lock()
	if c.requestID != requestID {
		c.mu.Unlock()
		return
	}
	c.cancel = nil
	if c.publish != nil {
		// Keep the state lock while publishing so a newer query cannot render
		// before this completed search has been committed.
		c.publish(all)
	}
	c.mu.Unlock()
}

func (c *Coordinator) Close() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.debounce != nil {
		c.debounce.Stop()
	}
	if c.cancel != nil {
		c.cancel()
	}
	c.debounce = nil
	c.cancel = nil
	c.requestID = uuid.Nil
}
