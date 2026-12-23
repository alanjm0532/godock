package request

import (
	_ "embed"

	"github.com/alanjm0532/godock/pkg/plugin"
)

//go:embed assets/request.png
var requestIcon []byte

func icon() plugin.Icon {
	return plugin.DataIcon(requestIcon)
}
