package launcher

import (
	"cmp"
	"slices"
	"strings"

	"github.com/egoist/mygo"
)

// filter ranks the apps matching the query: names starting with it first,
// then those with a word starting with it, those containing it, and those
// with its letters in order, as "vsc" finds Visual Studio Code.
func filter(apps []mygo.InstalledApp, query string) []mygo.InstalledApp {
	q := strings.ToLower(strings.TrimSpace(query))
	type ranked struct {
		app  mygo.InstalledApp
		rank int
	}
	var found []ranked
	for _, app := range apps {
		if r := rank(strings.ToLower(app.Name), q); r >= 0 {
			found = append(found, ranked{app, r})
		}
	}
	slices.SortStableFunc(found, func(a, b ranked) int { return cmp.Compare(a.rank, b.rank) })
	var results []mygo.InstalledApp
	for _, f := range found {
		results = append(results, f.app)
	}
	return results
}

func rank(name, q string) int {
	switch {
	case q == "" || strings.HasPrefix(name, q):
		return 0
	case strings.Contains(name, " "+q) || strings.Contains(name, "-"+q):
		return 1
	case strings.Contains(name, q):
		return 2
	}
	rest := name
	for _, r := range q {
		i := strings.IndexRune(rest, r)
		if i < 0 {
			return -1
		}
		rest = rest[i+len(string(r)):]
	}
	return 3
}
