package launcher

import (
	"cmp"
	"slices"
	"strings"

	"github.com/alanjm0532/godock/internal/constants"
	"github.com/egoist/mygo"
)

func filter(apps []mygo.InstalledApp, query string, recent []string) []rankedApp {
	q := strings.ToLower(query)
	recentRank := make(map[string]int, len(recent))
	for i, path := range recent {
		recentRank[path] = i
	}
	found := make([]rankedApp, 0, len(apps))
	for _, app := range apps {
		if isSelf(app) {
			continue
		}
		if r := rank(strings.ToLower(app.Name), q); r >= 0 {
			found = append(found, rankedApp{app: app, rank: r})
		}
	}
	slices.SortStableFunc(found, func(a, b rankedApp) int {
		if q == "" {
			aRecent, aFound := recentRank[a.app.Path]
			bRecent, bFound := recentRank[b.app.Path]
			if aFound != bFound {
				if aFound {
					return -1
				}
				return 1
			}
			if aFound && aRecent != bRecent {
				return cmp.Compare(aRecent, bRecent)
			}
		}
		return cmp.Compare(a.rank, b.rank)
	})
	return found
}

func isSelf(app mygo.InstalledApp) bool {
	id := strings.TrimSuffix(strings.ToLower(app.ID), ".desktop")
	return id == strings.ToLower(constants.AppIdentifier) || strings.EqualFold(app.Name, constants.AppName)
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
