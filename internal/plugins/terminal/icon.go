package terminal

import (
	_ "embed"

	"github.com/alanjm0532/godock/internal/app/entity"
)

//go:embed assets/terminal.png
var terminalIcon []byte

func icon() entity.Icon { return entity.DataIcon(terminalIcon) }
