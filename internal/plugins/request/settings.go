package request

import (
	"encoding/json"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"github.com/antlabs/pcurl"
	"github.com/egoist/mygo/ui/editor"
	"github.com/kballard/go-shellquote"
)

const maxSavedTabs = 10

type settings struct {
	Tabs []string `json:"tabs"`
}

// Snapshot the editable fields on the UI thread. The saver can serialize
// even a large body without reading a signal or a live editor.
type tabSnapshot struct {
	method, address string
	headers         []pair
	body            editor.Snapshot
	follow          bool
}

type tabSettings struct {
	latest     atomic.Pointer[[]tabSnapshot]
	stop, done chan struct{}
}

func (p *Request) snapshotTabs() {
	items := p.tabs.Get()
	// Choose by opening time, then preserve the user's drag order.
	indices := make([]int, 0, len(items))
	for i, w := range items {
		if strings.TrimSpace(w.address.Get()) != "" {
			indices = append(indices, i)
		}
	}
	if len(indices) > maxSavedTabs {
		slices.SortFunc(indices, func(a, b int) int { return items[a].opened.Compare(items[b].opened) })
		indices = indices[len(indices)-maxSavedTabs:]
		slices.Sort(indices)
	}
	snapshots := make([]tabSnapshot, 0, len(indices))
	for _, i := range indices {
		w := items[i]
		address := strings.TrimSpace(w.address.Peek())
		snapshots = append(snapshots, tabSnapshot{
			method: w.method.Get(), address: address, headers: w.headers.values(),
			body: w.body.Buffer.Snapshot(), follow: w.follow,
		})
	}
	p.saved.latest.Store(&snapshots)
}

func (s tabSnapshot) curl() string {
	args := []string{"curl", "-X", s.method, s.address}
	if s.follow {
		args = append(args, "-L")
	}
	for _, h := range s.headers {
		args = append(args, "-H", h.key+": "+h.value)
	}
	if s.body.Len() != 0 {
		var b strings.Builder
		s.body.WriteTo(&b)
		args = append(args, "--data-raw", b.String())
	}
	return shellquote.Join(args...)
}

// Restore the explicit fields emitted by tabSnapshot.curl. Building an
// HTTP request here would infer extra headers and interpret @ as a file.
func restoreTab(command string) (draft, bool) {
	args, err := shellquote.Split(command)
	if err != nil || len(args) == 0 || args[0] != "curl" {
		return draft{}, false
	}
	// The body is always last. Keep literal text such as "-H" out of
	// option parsing, which otherwise treats it as another flag.
	var body string
	if n := len(args); n >= 2 && args[n-2] == "--data-raw" {
		body, args = args[n-1], args[:n-2]
	}
	c := pcurl.ParseSlice(args)
	if c.Err != nil || c.URL2 == "" || c.Method == "" {
		return draft{}, false
	}
	d := draft{method: c.Method, address: c.URL2, follow: c.Location, body: body}
	for _, h := range c.Header {
		key, value, _ := strings.Cut(h, ": ")
		d.headers = append(d.headers, pair{key, value})
	}
	return d, true
}

func (p *Request) LoadSettings(raw json.RawMessage) error {
	var value settings
	if err := json.Unmarshal(raw, &value); err != nil {
		return err
	}
	var items []*workspace
	for _, cmd := range value.Tabs[max(0, len(value.Tabs)-maxSavedTabs):] {
		if d, ok := restoreTab(cmd); ok {
			items = append(items, newWorkspace(d))
		}
	}
	p.tabs.Set(items)
	p.selected.Set(len(items) - 1)
	p.snapshotTabs()
	return nil
}

func (p *Request) SettingsData() (any, error) {
	value := settings{Tabs: []string{}}
	if tabs := p.saved.latest.Load(); tabs != nil {
		for _, tab := range *tabs {
			value.Tabs = append(value.Tabs, tab.curl())
		}
	}
	return value, nil
}

func (p *Request) StartSettingsTimer(save func()) {
	if p.saved.stop != nil || p.closed {
		return
	}
	stop, done := make(chan struct{}), make(chan struct{})
	p.saved.stop, p.saved.done = stop, done
	last := p.saved.latest.Load()
	go func() {
		defer close(done)
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		flush := func() {
			if now := p.saved.latest.Load(); now != last {
				last = now
				save()
			}
		}
		for {
			select {
			case <-ticker.C:
				flush()
			case <-stop:
				flush()
				return
			}
		}
	}()
}

func (p *Request) StopSettingsTimer() {
	if p.saved.stop == nil {
		return
	}
	close(p.saved.stop)
	<-p.saved.done
	p.saved.stop, p.saved.done = nil, nil
}
