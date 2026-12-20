package app

import (
	"cmp"
	"context"
	"errors"
	"log"
	"slices"
	"strconv"
	"sync"
	"time"

	"github.com/alanjm0532/godock/pkg/plugin"
)

const (
	inputDebounceDelay  = 100 * time.Millisecond
	snapshotDelay       = 30 * time.Millisecond
	initialReplaceDelay = 100 * time.Millisecond
)

// Snapshot is the host's current view of all plugin results.
type Snapshot struct {
	Results []plugin.Result
	Loading bool
	Errors  []string
}

type pluginInfo struct {
	plugin   plugin.Plugin
	manifest plugin.Manifest
}

type session struct {
	generation     uint64
	request        plugin.SearchRequest
	previous       []plugin.Result
	results        map[string]map[string]plugin.Result
	errors         []string
	remaining      int
	loading        bool
	replaced       bool
	snapshotQueued bool
}

// Coordinator runs all registered plugins for each query and publishes
// incremental, aggregated snapshots to the host window.
type Coordinator struct {
	mu         sync.Mutex
	plugins    []pluginInfo
	current    *session
	cancel     context.CancelFunc
	debounce   *time.Timer
	generation uint64
	visible    []plugin.Result
	publish    func(Snapshot)
}

func NewCoordinator(plugins []plugin.Plugin, publish func(Snapshot)) *Coordinator {
	infos := make([]pluginInfo, 0, len(plugins))
	for _, p := range plugins {
		if p == nil {
			continue
		}
		infos = append(infos, pluginInfo{plugin: p, manifest: p.Manifest()})
	}
	return &Coordinator{plugins: infos, publish: publish}
}

// SetPlugins replaces the plugins used by future searches and refreshes the
// current query so a settings change takes effect immediately.
func (c *Coordinator) SetPlugins(plugins []plugin.Plugin) {
	infos := make([]pluginInfo, 0, len(plugins))
	for _, p := range plugins {
		if p == nil {
			continue
		}
		infos = append(infos, pluginInfo{plugin: p, manifest: p.Manifest()})
	}
	c.mu.Lock()
	query := ""
	if c.current != nil {
		query = c.current.request.Query
	}
	c.plugins = infos
	c.mu.Unlock()
	c.Search(query)
}

// QueryChanged schedules a search after the input has been idle for 100ms.
// The currently visible result list remains in place while the timer runs.
func (c *Coordinator) QueryChanged(query string) {
	c.mu.Lock()
	if c.debounce == nil && c.current != nil && c.current.generation == c.generation && c.current.request.Query == query {
		c.mu.Unlock()
		return
	}
	if c.debounce != nil {
		c.debounce.Stop()
	}
	if c.cancel != nil {
		c.cancel()
	}
	c.generation++
	generation := c.generation
	c.debounce = time.AfterFunc(inputDebounceDelay, func() {
		c.search(query, generation)
	})
	c.mu.Unlock()
}

// Search starts a search immediately. It is used when the window opens or
// when a non-input event, such as a language change, needs a fresh search.
func (c *Coordinator) Search(query string) {
	c.search(query, 0)
}

func (c *Coordinator) search(query string, expectedGeneration uint64) {
	c.mu.Lock()
	if expectedGeneration != 0 {
		if c.generation != expectedGeneration {
			c.mu.Unlock()
			return
		}
		c.debounce = nil
	}
	if c.debounce != nil {
		c.debounce.Stop()
		c.debounce = nil
	}
	if c.cancel != nil {
		c.cancel()
	}
	ctx, cancel := context.WithCancel(context.Background())
	c.cancel = cancel
	c.generation++
	generation := c.generation
	previous := slices.Clone(c.visible)
	s := &session{
		generation: generation,
		request: plugin.SearchRequest{
			Query:     query,
			RequestID: formatRequestID(generation),
			Limit:     100,
		},
		previous:  previous,
		results:   make(map[string]map[string]plugin.Result),
		remaining: len(c.plugins),
		loading:   len(c.plugins) > 0,
	}
	c.current = s
	initial := c.snapshotLocked(s)
	c.mu.Unlock()
	c.publish(initial)

	if len(c.plugins) > 0 {
		time.AfterFunc(initialReplaceDelay, func() { c.replaceAfterDelay(generation) })
	}
	for _, info := range c.plugins {
		go c.run(ctx, generation, s.request, info)
	}
}

func (c *Coordinator) Close() {
	c.mu.Lock()
	if c.debounce != nil {
		c.debounce.Stop()
	}
	if c.cancel != nil {
		c.cancel()
	}
	c.debounce = nil
	c.cancel = nil
	c.current = nil
	c.generation++
	c.mu.Unlock()
}

func (c *Coordinator) run(ctx context.Context, generation uint64, request plugin.SearchRequest, info pluginInfo) {
	sink := &sink{coordinator: c, generation: generation, pluginID: info.manifest.ID}
	err := info.plugin.Search(ctx, request, sink)
	c.finished(generation, info.manifest.ID, err)
}

func (c *Coordinator) emit(generation uint64, pluginID string, result plugin.Result, mode eventMode) {
	c.mu.Lock()
	if c.generation != generation || c.current == nil || c.current.generation != generation {
		c.mu.Unlock()
		return
	}
	result.PluginID = pluginID
	identity := result.UniqueKey
	if identity == "" {
		c.mu.Unlock()
		return
	}
	results := c.current.results[pluginID]
	if results == nil {
		results = map[string]plugin.Result{}
		c.current.results[pluginID] = results
	}
	switch mode {
	case eventAdd, eventUpdate:
		results[identity] = result
	case eventRemove:
		delete(results, identity)
	}
	if c.current.replaced {
		c.scheduleLocked(generation)
	}
	c.mu.Unlock()
}

func (c *Coordinator) finished(generation uint64, pluginID string, err error) {
	var snapshot *Snapshot
	c.mu.Lock()
	if c.generation != generation || c.current == nil || c.current.generation != generation {
		c.mu.Unlock()
		return
	}
	if err != nil && !errors.Is(err, context.Canceled) {
		c.current.errors = append(c.current.errors, pluginID+": "+err.Error())
		log.Printf("plugin %s search: %v", pluginID, err)
	}
	if c.current.remaining > 0 {
		c.current.remaining--
	}
	c.current.loading = c.current.remaining > 0
	if !c.current.replaced && !c.current.loading {
		snapshot = c.replaceLocked(c.current)
	} else if c.current.replaced {
		c.scheduleLocked(generation)
	}
	c.mu.Unlock()
	if snapshot != nil {
		c.publish(*snapshot)
	}
}

func (c *Coordinator) replaceAfterDelay(generation uint64) {
	var snapshot *Snapshot
	c.mu.Lock()
	if c.generation != generation || c.current == nil || c.current.generation != generation || c.current.replaced {
		c.mu.Unlock()
		return
	}
	if c.currentResultCountLocked(c.current) > 0 || !c.current.loading {
		snapshot = c.replaceLocked(c.current)
	}
	c.mu.Unlock()
	if snapshot != nil {
		c.publish(*snapshot)
	}
}

func (c *Coordinator) replaceLocked(s *session) *Snapshot {
	if s.replaced {
		return nil
	}
	s.replaced = true
	snapshot := c.snapshotLocked(s)
	c.visible = slices.Clone(snapshot.Results)
	return &snapshot
}

func (c *Coordinator) scheduleLocked(generation uint64) {
	if c.current == nil || c.current.generation != generation || !c.current.replaced || c.current.snapshotQueued {
		return
	}
	c.current.snapshotQueued = true
	time.AfterFunc(snapshotDelay, func() {
		var snapshot Snapshot
		c.mu.Lock()
		if c.generation != generation || c.current == nil || c.current.generation != generation {
			c.mu.Unlock()
			return
		}
		c.current.snapshotQueued = false
		snapshot = c.snapshotLocked(c.current)
		c.visible = slices.Clone(snapshot.Results)
		c.mu.Unlock()
		c.publish(snapshot)
	})
}

func (c *Coordinator) snapshotLocked(s *session) Snapshot {
	if !s.replaced && s.loading {
		return Snapshot{Results: slices.Clone(s.previous), Loading: true, Errors: slices.Clone(s.errors)}
	}
	all := c.resultsLocked(s)
	// Priority has already been packed into Score when each result was emitted.
	slices.SortStableFunc(all, func(a, b plugin.Result) int {
		return cmp.Compare(b.Score, a.Score)
	})
	return Snapshot{Results: all, Loading: s.loading, Errors: slices.Clone(s.errors)}
}

func (c *Coordinator) resultsLocked(s *session) []plugin.Result {
	all := make([]plugin.Result, 0)
	for _, info := range c.plugins {
		for _, result := range s.results[info.manifest.ID] {
			all = append(all, result)
		}
	}
	return all
}

func (c *Coordinator) currentResultCountLocked(s *session) int {
	count := 0
	for _, results := range s.results {
		count += len(results)
	}
	return count
}

func formatRequestID(generation uint64) string {
	return "search-" + strconv.FormatUint(generation, 10)
}

type eventMode uint8

const (
	eventAdd eventMode = iota
	eventUpdate
	eventRemove
)

type sink struct {
	coordinator *Coordinator
	generation  uint64
	pluginID    string
}

func (s *sink) Add(result plugin.Result) {
	s.coordinator.emit(s.generation, s.pluginID, result, eventAdd)
}

func (s *sink) Update(result plugin.Result) {
	s.coordinator.emit(s.generation, s.pluginID, result, eventUpdate)
}

func (s *sink) Remove(key string) {
	s.coordinator.emit(s.generation, s.pluginID, plugin.Result{UniqueKey: key}, eventRemove)
}
