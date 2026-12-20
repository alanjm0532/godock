package calculator

import (
	_ "embed"

	"github.com/alanjm0532/godock/pkg/plugin"
)

//go:embed assets/calculator.png
var calculatorIcon []byte

func icon() plugin.Icon {
	return plugin.DataIcon(calculatorIcon)
}
