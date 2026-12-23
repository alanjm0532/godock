package diff

import (
	_ "embed"

	"github.com/alanjm0532/godock/pkg/plugin"
)

//go:embed assets/diff.png
var diffIcon []byte

func icon() plugin.Icon { return plugin.DataIcon(diffIcon) }
