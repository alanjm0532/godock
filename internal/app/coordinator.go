package app

import (
	"cmp"
	"context"
	"log"
	"runtime/debug"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/alanjm0532/godock/internal/app/entity"
	"github.com/alanjm0532/godock/internal/util"
	"github.com/google/uuid"
)

const inputDebounceDelay = 150 * time.Millisecond

type pluginInfo struct {
	plugin   entity.Plugin
	manifest entity.Manifest
}

type pluginSearchIndex struct {
	plugins []pluginInfo
	cache   *util.PrefixMatchCache
}

type pluginShortcut struct {
	plugin entity.Plugin
}

// Coordinator runs all registered plugins for a query, then publishes one
// complete, sorted result list.
type Coordinator struct {
	mu        sync.Mutex
	index     pluginSearchIndex
	cancel    context.CancelFunc
	debounce  *time.Timer
	query     string
	requestID uuid.UUID
	publish   func(string, []entity.Result)
}

func NewCoordinator(plugins []entity.Plugin, keywords map[string][]string, publish func(string, []entity.Result)) *Coordinator {
	return &Coordinator{index: buildPluginSearchIndex(plugins, keywords), publish: publish}
}

func (c *Coordinator) tabPressHandler(pluginID string) entity.TabPressHandler {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, info := range c.index.plugins {
		if info.manifest.ID == pluginID && info.manifest.SupportsTabPress {
			handler, _ := info.plugin.(entity.TabPressHandler)
			return handler
		}
	}
	return nil
}

func manifestKeywords(manifest entity.Manifest) []string {
	return append([]string{manifest.Name}, manifest.SearchKeywords...)
}

func buildPluginSearchIndex(plugins []entity.Plugin, customKeywords map[string][]string) pluginSearchIndex {
	index := pluginSearchIndex{plugins: make([]pluginInfo, 0, len(plugins))}
	keywords := make([][]string, 0, len(plugins))
	prefixes := make([][]string, 0, len(plugins))
	for _, p := range plugins {
		if p == nil {
			continue
		}
		manifest := p.Manifest()
		index.plugins = append(index.plugins, pluginInfo{plugin: p, manifest: manifest})
		words := manifestKeywords(manifest)
		if _, opensWindow := p.(entity.WindowOpener); opensWindow {
			words = append(words, customKeywords[manifest.ID]...)
		}
		keywords = append(keywords, util.NormalizeSearchKeywords(words))
		prefixes = append(prefixes, util.NormalizeSearchKeywords(manifest.SearchPrefixes))
	}
	index.cache = util.NewPrefixMatchCacheWithLeading(keywords, prefixes)
	return index
}

// SetPlugins replaces the plugins used by future searches and refreshes the
// current query so a settings change takes effect immediately.
func (c *Coordinator) SetPlugins(plugins []entity.Plugin, keywords map[string][]string) {
	c.mu.Lock()
	c.index = buildPluginSearchIndex(plugins, keywords)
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
	index := c.index
	ctx, cancel := context.WithCancel(context.Background())
	c.query = query
	c.cancel = cancel
	c.mu.Unlock()

	plugins := index.plugins
	results := make([][]entity.Result, len(plugins))
	request := entity.SearchRequest{
		Query:     strings.TrimSpace(query),
		RequestID: requestID,
		Limit:     10,
	}
	keywordMatches := make([]bool, len(plugins))
	for _, match := range index.cache.Match(request.Query) {
		keywordMatches[match.ItemIndex] = true
	}
	prefixMatches := make([]bool, len(plugins))
	for _, match := range index.cache.MatchLeading(request.Query) {
		prefixMatches[match] = true
	}
	var waitGroup sync.WaitGroup
	for i, info := range plugins {
		pluginRequest := request
		pluginRequest.KeywordMatch = keywordMatches[i]
		pluginRequest.SearchPrefixMatch = prefixMatches[i]
		if (request.Query == "" && !info.manifest.SearchEmptyQuery) ||
			(request.Query != "" && info.manifest.SearchByKeyword && !pluginRequest.KeywordMatch && !pluginRequest.SearchPrefixMatch) {
			continue
		}
		waitGroup.Go(func() {
			defer func() {
				if recovered := recover(); recovered != nil {
					results[i] = nil
					log.Printf("entity %s search panicked (request %s): %v\n%s",
						info.manifest.ID, pluginRequest.RequestID, recovered, debug.Stack(),
					)
				}
			}()

			results[i] = info.plugin.Search(ctx, pluginRequest)
			_, opensWindow := info.plugin.(entity.WindowOpener)
			if pluginRequest.KeywordMatch && (!opensWindow || len(results[i]) == 0) {
				results[i] = append(results[i], entity.Result{
					ID: "entity-shortcut", UniqueKey: "entity-shortcut",
					Display:    entity.Display{Mode: entity.DisplayModeSingleLine, Title: info.manifest.Name},
					Executable: true,
					Payload:    pluginShortcut{plugin: info.plugin},
				})
			}
		})
	}
	waitGroup.Wait()

	if ctx.Err() != nil {
		return
	}

	all := make([]entity.Result, 0)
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
	slices.SortStableFunc(all, func(a, b entity.Result) int {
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
		c.publish(query, all)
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
