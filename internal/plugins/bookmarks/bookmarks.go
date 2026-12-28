// Package bookmarks searches bookmarks stored by desktop browsers.
package bookmarks

import (
	"cmp"
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/alanjm0532/godock/internal/constants"
	"github.com/alanjm0532/godock/internal/plugins/bookmarks/chromium"
	bookmarksLocales "github.com/alanjm0532/godock/internal/plugins/bookmarks/locales"
	"github.com/alanjm0532/godock/internal/plugins/bookmarks/model"
	"github.com/alanjm0532/godock/internal/plugins/bookmarks/safari"
	appstyle "github.com/alanjm0532/godock/internal/style"
	"github.com/alanjm0532/godock/internal/util"
	"github.com/alanjm0532/godock/pkg/plugin"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

const (
	defaultBookmarkLimit = 1000
	bookmarkCacheTTL     = time.Minute
)

//go:embed assets/chrome.png
var chromeIcon []byte

//go:embed assets/chromium.png
var chromiumIcon []byte

//go:embed assets/edge.png
var edgeIcon []byte

//go:embed assets/safari.png
var safariIcon []byte

type settings struct {
	Limit int `json:"limit"`
}

type bookmarkSnapshot struct {
	items        []model.Bookmark
	searchFields []bookmarkSearchFields
}

type bookmarkSearchFields struct {
	title    string
	hostname string
}

type bookmarkMatch struct {
	itemIndex    int
	position     int
	targetLength int
}

type bookmarkPayload struct {
	URL string
}

type Bookmarks struct {
	mu          sync.RWMutex
	limit       int
	limitSignal *ui.Signal[string]
	cache       *util.RefreshCache[bookmarkSnapshot]
	access      *util.FileAccess
}

func New() *Bookmarks {
	return &Bookmarks{
		limit:       defaultBookmarkLimit,
		limitSignal: ui.NewSignal(strconv.Itoa(defaultBookmarkLimit)),
		cache:       util.NewRefreshCache[bookmarkSnapshot](bookmarkCacheTTL),
	}
}

func (p *Bookmarks) Manifest() plugin.Manifest {
	return plugin.Manifest{
		ID:                 constants.BookmarksPluginID,
		Name:               bookmarksLocales.Message("name"),
		Description:        bookmarksLocales.Message("description"),
		Priority:           constants.BookmarksPriority,
		SettingsPriority:   constants.BookmarksSettingsPriority,
		SearchEmptyQuery:   false,
		DisabledByDefault:  true,
		RequiresFileAccess: true,
	}
}

func (p *Bookmarks) Search(ctx context.Context, request plugin.SearchRequest) []plugin.Result {
	if request.Query == "" {
		return nil
	}
	p.mu.Lock()
	access := util.CurrentFileAccess()
	// A permission change must drop cached results from inaccessible browsers immediately.
	if p.access != access {
		p.access = access
		p.cache = util.NewRefreshCache[bookmarkSnapshot](bookmarkCacheTTL)
	}
	cache := p.cache
	limit := p.limit
	p.mu.Unlock()
	snapshot, err := cache.Get(ctx, func() (bookmarkSnapshot, error) {
		return loadBookmarks(access, limit)
	})
	if err != nil {
		return nil
	}
	if ctxErr := ctx.Err(); ctxErr != nil {
		return nil
	}
	matches := snapshot.match(ctx, request.Query, request.Limit)
	results := make([]plugin.Result, 0, len(matches))
	for index, match := range matches {
		item := snapshot.items[match.itemIndex]
		results = append(results, plugin.Result{
			ID:        item.URL,
			UniqueKey: item.URL,
			PluginID:  constants.BookmarksPluginID,
			Display: plugin.Display{
				Mode:     plugin.DisplayModeTwoLine,
				Title:    item.Name,
				Subtitle: item.URL,
				Icon:     iconForBrowser(item.Browser),
			},
			Index:      index,
			Executable: true,
			Payload:    bookmarkPayload{URL: item.URL},
		})
	}
	return results
}

func (s bookmarkSnapshot) match(ctx context.Context, query string, limit int) []bookmarkMatch {
	var matches []bookmarkMatch
	lowerQuery := strings.ToLower(query)
	for index, fields := range s.searchFields {
		if ctx.Err() != nil {
			return nil
		}
		best := bookmarkMatch{position: -1}
		for _, target := range [...]string{fields.title, fields.hostname} {
			offset := strings.Index(target, lowerQuery)
			if offset < 0 {
				continue
			}
			match := bookmarkMatch{
				itemIndex:    index,
				position:     utf8.RuneCountInString(target[:offset]),
				targetLength: utf8.RuneCountInString(target),
			}
			if best.position < 0 || compareBookmarkMatches(match, best) < 0 {
				best = match
			}
		}
		if best.position >= 0 {
			matches = append(matches, best)
		}
	}

	slices.SortStableFunc(matches, compareBookmarkMatches)
	if limit > 0 && len(matches) > limit {
		matches = matches[:limit]
	}
	return matches
}

func compareBookmarkMatches(a, b bookmarkMatch) int {
	if order := cmp.Compare(a.position, b.position); order != 0 {
		return order
	}
	return cmp.Compare(a.targetLength, b.targetLength)
}

func iconForBrowser(browser util.Browser) plugin.Icon {
	switch browser {
	case util.BrowserChrome:
		return plugin.DataIcon(chromeIcon)
	case util.BrowserChromium:
		return plugin.DataIcon(chromiumIcon)
	case util.BrowserEdge:
		return plugin.DataIcon(edgeIcon)
	case util.BrowserSafari:
		return plugin.DataIcon(safariIcon)
	default:
		return plugin.Icon{}
	}
}

func (p *Bookmarks) Execute(ctx context.Context, request plugin.ExecuteRequest) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	payload, ok := plugin.PayloadAs[bookmarkPayload](request.Result)
	if !ok || payload.URL == "" {
		return fmt.Errorf("bookmark result has invalid URL")
	}
	return mygo.Shell.OpenExternal(payload.URL)
}

func (p *Bookmarks) LoadSettings(raw json.RawMessage) error {
	if len(raw) == 0 {
		return nil
	}
	var value settings
	if err := json.Unmarshal(raw, &value); err != nil {
		return err
	}
	limit := normalizeLimit(value.Limit)
	p.mu.Lock()
	p.limit = limit
	p.cache = util.NewRefreshCache[bookmarkSnapshot](bookmarkCacheTTL)
	p.mu.Unlock()
	p.limitSignal.Set(strconv.Itoa(limit))
	return nil
}

func (p *Bookmarks) SettingsData() (any, error) {
	p.mu.RLock()
	limit := p.limit
	p.mu.RUnlock()
	return settings{Limit: limit}, nil
}

func (p *Bookmarks) RenderSettings(ctx plugin.SettingsContext) {
	ui.Row().Style(appstyle.SettingsRow).Children(func() {
		ui.Column().Style(appstyle.SettingsRowText).Children(func() {
			ui.Text(bookmarksLocales.Message("limit")).Style(appstyle.SettingsLabel)
			ui.Text(bookmarksLocales.Message("limitDescription")).Style(appstyle.SettingsDescription)
		})
		ui.TextInput(p.limitSignal).
			Placeholder(bookmarksLocales.Message("limitPlaceholder")).
			Label(bookmarksLocales.Message("limit")).
			OnChange(func() {
				value, err := strconv.Atoi(strings.TrimSpace(p.limitSignal.Peek()))
				if err != nil {
					return
				}
				value = normalizeLimit(value)
				p.limitSignal.Set(strconv.Itoa(value))
				p.mu.Lock()
				if p.limit == value {
					p.mu.Unlock()
					return
				}
				p.limit = value
				p.cache = util.NewRefreshCache[bookmarkSnapshot](bookmarkCacheTTL)
				p.mu.Unlock()
				if ctx.Save != nil {
					ctx.Save()
				}
				if ctx.Refresh != nil {
					ctx.Refresh()
				}
			}).Style(appstyle.SettingsSelect)
	})
}

func loadBookmarks(access *util.FileAccess, limit int) (bookmarkSnapshot, error) {
	items := make([]model.Bookmark, 0)
	defaultBrowser := util.DefaultBrowser
	for _, source := range chromium.Discover(access) {
		bookmarks, err := chromium.ParseFile(source)
		if err != nil {
			continue
		}
		items = append(items, bookmarks...)
	}
	items = append(items, safari.Load(access)...)
	items = deduplicateByDefaultBrowser(items, defaultBrowser)
	if len(items) > limit {
		items = items[:limit]
	}
	return newBookmarkSnapshot(items), nil
}

func newBookmarkSnapshot(items []model.Bookmark) bookmarkSnapshot {
	snapshot := bookmarkSnapshot{
		items:        items,
		searchFields: make([]bookmarkSearchFields, len(items)),
	}
	for index, item := range items {
		fields := &snapshot.searchFields[index]
		if item.Name != item.URL {
			fields.title = strings.ToLower(strings.TrimSpace(item.Name))
		}
		if parsed, err := url.Parse(item.URL); err == nil {
			fields.hostname = strings.ToLower(strings.TrimSuffix(parsed.Hostname(), "."))
		}
	}
	return snapshot
}

func deduplicateByDefaultBrowser(items []model.Bookmark, defaultBrowser util.Browser) []model.Bookmark {
	result := make([]model.Bookmark, 0, len(items))
	indices := make(map[string]int, len(items))
	for _, item := range items {
		index, exists := indices[item.URL]
		if !exists {
			indices[item.URL] = len(result)
			result = append(result, item)
			continue
		}
		previous := result[index]
		if item.Browser == defaultBrowser && previous.Browser != defaultBrowser {
			result[index] = item
		}
	}
	return result
}

func normalizeLimit(value int) int {
	if value < 1 {
		return defaultBookmarkLimit
	}
	return value
}
