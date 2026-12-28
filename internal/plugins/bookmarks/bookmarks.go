// Package bookmarks searches bookmarks stored by desktop browsers.
package bookmarks

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"net/netip"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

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
	"golang.org/x/net/publicsuffix"
)

const (
	defaultBookmarkLimit = 1000
	maxBookmarkLimit     = 1000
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
	items []model.Bookmark
	cache *util.PrefixMatchCache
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
	p.mu.Unlock()
	snapshot, err := cache.Get(ctx, func() (bookmarkSnapshot, error) {
		return p.load(access)
	})
	if err != nil {
		return nil
	}
	if ctxErr := ctx.Err(); ctxErr != nil {
		return nil
	}
	matches := snapshot.cache.Match(request.Query)
	sort.SliceStable(matches, func(i, j int) bool { return matches[i].Score < matches[j].Score })
	if request.Limit > 0 && len(matches) > request.Limit {
		matches = matches[:request.Limit]
	}
	results := make([]plugin.Result, 0, len(matches))
	for index, match := range matches {
		item := snapshot.items[match.ItemIndex]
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
	p.cache.Invalidate()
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
				p.cache.Invalidate()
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

func (p *Bookmarks) load(access *util.FileAccess) (bookmarkSnapshot, error) {
	p.mu.RLock()
	limit := p.limit
	p.mu.RUnlock()
	items := make([]model.Bookmark, 0)
	defaultBrowser := util.DefaultBrowser
	for _, source := range chromium.Discover(access) {
		bookmarks, err := chromium.ParseFile(source)
		if err != nil {
			continue
		}
		items = append(items, bookmarks...)
	}
	if util.IsDarwin() {
		for _, path := range safari.Discover(access) {
			bookmarks, err := safari.ParseFile(path)
			if err != nil {
				continue
			}
			items = append(items, bookmarks...)
			if len(bookmarks) == 0 {
				if builtInPath := safari.BuiltInPath(); builtInPath != "" {
					builtIns, builtInErr := safari.ParseFile(builtInPath)
					if builtInErr == nil {
						items = append(items, builtIns...)
					}
				}
			}
		}
	}
	items = deduplicateByDefaultBrowser(items, defaultBrowser)
	if len(items) > limit {
		items = items[:limit]
	}
	keywords := make([][]string, len(items))
	for index, item := range items {
		keywords[index] = bookmarkKeywords(item)
	}
	return bookmarkSnapshot{items: items, cache: util.NewPrefixMatchCache(keywords)}, nil
}

func bookmarkKeywords(item model.Bookmark) []string {
	var words []string
	if item.Name != item.URL {
		words = append(words, item.Name)
	}
	parsed, err := url.Parse(item.URL)
	if err != nil {
		return words
	}
	host := strings.ToLower(strings.TrimSuffix(parsed.Hostname(), "."))
	if _, parseErr := netip.ParseAddr(host); parseErr == nil {
		return append(words, host)
	}
	// Strip public suffixes such as com and co.uk before indexing the domain labels.
	if suffix, icann := publicsuffix.PublicSuffix(host); icann {
		host = strings.TrimSuffix(host, "."+suffix)
	}
	host = strings.TrimPrefix(host, "www.")
	return util.NormalizeSearchKeywords(append(words, strings.Split(host, ".")...))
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
	if value > maxBookmarkLimit {
		return maxBookmarkLimit
	}
	return value
}
