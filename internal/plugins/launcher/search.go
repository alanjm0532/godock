package launcher

import (
	"cmp"
	"slices"
	"strings"

	"github.com/egoist/mygo"
)

func filter(apps []mygo.InstalledApp, query string) []rankedApp {
	q := strings.ToLower(strings.TrimSpace(query))
	found := make([]rankedApp, 0, len(apps))
	for _, app := range apps {
		if r := rank(strings.ToLower(app.Name), q); r >= 0 {
			found = append(found, rankedApp{app: app, rank: r})
		}
	}
	slices.SortStableFunc(found, func(a, b rankedApp) int { return cmp.Compare(a.rank, b.rank) })
	return found
}

func rank(name, query string) int {
	switch {
	case query == "" || strings.HasPrefix(name, query):
		return 0
	case strings.Contains(name, " "+query) || strings.Contains(name, "-"+query):
		return 1
	case strings.Contains(name, query):
		return 2
	}
	rest := name
	for _, r := range query {
		i := strings.IndexRune(rest, r)
		if i < 0 {
			return -1
		}
		rest = rest[i+len(string(r)):]
	}
	return 3
}
