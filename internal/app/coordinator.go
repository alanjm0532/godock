package app

import (
	"cmp"
	"context"
	"log"
	"slices"
	"strconv"
	"sync"
	"time"

	"github.com/alanjm0532/godock/pkg/plugin"
)

const snapshotDelay = 30 * time.Millisecond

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
	generation uint64
	request    plugin.SearchRequest
	results    map[string]map[string]plugin.Result
	errors     []string
	remaining  int
	loading    bool
	scheduled  bool
}

// Coordinator runs all registered plugins for each query and publishes
// incremental, aggregated snapshots to the host window.
type Coordinator struct {
	mu         sync.Mutex
	plugins    []pluginInfo
	current    *session
	cancel     context.CancelFunc
	generation uint64
	publish    func(Snapshot)
}

func NewCoordinator(plugins []plugin.Plugin, publish func(Snapshot)) *Coordinator {
	infos := make([]pluginInfo, 0, len(plugins))
	for _, p := range plugins {
		if p == nil || !p.Manifest().Enabled {
			continue
		}
		infos = append(infos, pluginInfo{plugin: p, manifest: p.Manifest()})
	}
	return &Coordinator{plugins: infos, publish: publish}
}

// Search starts a new session and cancels the previous one. Results are
// published as plugins emit them, so slow plugins do not block fast ones.
func (c *Coordinator) Search(query string) {
	c.mu.Lock()
	if c.cancel != nil {
		c.cancel()
	}
	ctx, cancel := context.WithCancel(context.Background())
	c.cancel = cancel
	c.generation++
	generation := c.generation
	s := &session{
		generation: generation,
		request: plugin.SearchRequest{
			Query:     query,
			RequestID: formatRequestID(generation),
			Limit:     100,
		},
		results:   make(map[string]map[string]plugin.Result),
		remaining: len(c.plugins),
		loading:   len(c.plugins) > 0,
	}
	c.current = s
	initial := c.snapshotLocked(s)
	c.mu.Unlock()
	c.publish(initial)

	for _, info := range c.plugins {
		go c.run(ctx, generation, s.request, info)
	}
}

func (c *Coordinator) Close() {
	c.mu.Lock()
	if c.cancel != nil {
		c.cancel()
	}
	c.cancel = nil
	c.current = nil
	c.mu.Unlock()
}

func (c *Coordinator) run(ctx context.Context, generation uint64, request plugin.SearchRequest, info pluginInfo) {
	sink := &sink{coordinator: c, generation: generation, pluginID: info.manifest.ID}
	err := info.plugin.Search(ctx, request, sink)
	c.finished(generation, info.manifest.ID, err)
}

func (c *Coordinator) emit(generation uint64, pluginID string, result plugin.Result, mode eventMode) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.current == nil || c.current.generation != generation {
		return
	}
	result.PluginID = pluginID
	if result.ID == "" {
		return
	}
	results := c.current.results[pluginID]
	if results == nil {
		results = map[string]plugin.Result{}
		c.current.results[pluginID] = results
	}
	switch mode {
	case eventAdd, eventUpdate:
		results[result.ID] = result
	case eventRemove:
		delete(results, result.ID)
	}
	c.scheduleLocked(generation)
}

func (c *Coordinator) finished(generation uint64, pluginID string, err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.current == nil || c.current.generation != generation {
		return
	}
	if err != nil && err != context.Canceled {
		c.current.errors = append(c.current.errors, pluginID+": "+err.Error())
		log.Printf("plugin %s search: %v", pluginID, err)
	}
	if c.current.remaining > 0 {
		c.current.remaining--
	}
	c.current.loading = c.current.remaining > 0
	c.scheduleLocked(generation)
}

func (c *Coordinator) scheduleLocked(generation uint64) {
	if c.current == nil || c.current.generation != generation || c.current.scheduled {
		return
	}
	c.current.scheduled = true
	time.AfterFunc(snapshotDelay, func() {
		c.mu.Lock()
		if c.current == nil || c.current.generation != generation {
			c.mu.Unlock()
			return
		}
		c.current.scheduled = false
		snapshot := c.snapshotLocked(c.current)
		c.mu.Unlock()
		c.publish(snapshot)
	})
}

func (c *Coordinator) snapshotLocked(s *session) Snapshot {
	all := make([]plugin.Result, 0)
	for _, info := range c.plugins {
		for _, result := range s.results[info.manifest.ID] {
			all = append(all, result)
		}
	}
	slices.SortStableFunc(all, func(a, b plugin.Result) int {
		if result := cmp.Compare(b.Score, a.Score); result != 0 {
			return result
		}
		pa, pb := c.priority(a.PluginID), c.priority(b.PluginID)
		if result := cmp.Compare(pb, pa); result != 0 {
			return result
		}
		return cmp.Compare(a.Title, b.Title)
	})
	return Snapshot{
		Results: all,
		Loading: s.loading,
		Errors:  slices.Clone(s.errors),
	}
}

func (c *Coordinator) priority(id string) int {
	for _, info := range c.plugins {
		if info.manifest.ID == id {
			return info.manifest.Priority
		}
	}
	return 0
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

func (s *sink) Remove(resultID string) {
	s.coordinator.emit(s.generation, s.pluginID, plugin.Result{ID: resultID}, eventRemove)
}
