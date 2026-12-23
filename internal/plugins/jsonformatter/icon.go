package jsonformatter

import (
	_ "embed"

	"github.com/alanjm0532/godock/pkg/plugin"
)

//go:embed assets/jsonformatter.png
var jsonFormatterIcon []byte

func icon() plugin.Icon {
	return plugin.DataIcon(jsonFormatterIcon)
}
