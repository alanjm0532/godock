package launcher

import (
	"testing"

	"github.com/egoist/mygo"
)

func TestRank(t *testing.T) {
	tests := []struct {
		name string
		q    string
		want int
	}{
		{name: "empty query", q: "", want: 0},
		{name: "prefix", q: "vis", want: 0},
		{name: "word prefix", q: "studio", want: 1},
		{name: "hyphen prefix", q: "code", want: 1},
		{name: "contains", q: "ual s", want: 2},
		{name: "subsequence", q: "vsc", want: 3},
		{name: "no match", q: "xyz", want: -1},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := rank("visual studio-code", test.q); got != test.want {
				t.Fatalf("rank(%q, %q) = %d, want %d", "visual studio-code", test.q, got, test.want)
			}
		})
	}
}

func TestFilterRanksMatchesAndPreservesStableOrder(t *testing.T) {
	apps := []mygo.InstalledApp{
		{Name: "Visual Studio Code", Path: "vsc"},
		{Name: "Code Editor", Path: "code"},
		{Name: "Vim", Path: "vim"},
		{Name: "Studio", Path: "studio"},
	}

	got := filter(apps, "v")
	if len(got) != 2 {
		t.Fatalf("filter returned %d apps, want 2", len(got))
	}
	if got[0].Path != "vsc" || got[1].Path != "vim" {
		t.Fatalf("filter order = %q, %q, want %q, %q", got[0].Path, got[1].Path, "vsc", "vim")
	}
}

func TestFilterTrimsAndIgnoresCase(t *testing.T) {
	apps := []mygo.InstalledApp{{Name: "Visual Studio Code", Path: "vsc"}}
	got := filter(apps, "  VIS  ")
	if len(got) != 1 || got[0].Path != "vsc" {
		t.Fatalf("filter result = %#v, want Visual Studio Code", got)
	}
}
