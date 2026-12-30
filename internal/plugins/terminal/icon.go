package terminal

import (
	_ "embed"

	"github.com/alanjm0532/godock/pkg/plugin"
)

//go:embed assets/terminal.png
var terminalIcon []byte

func icon() plugin.Icon { return plugin.DataIcon(terminalIcon) }
