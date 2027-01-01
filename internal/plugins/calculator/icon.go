package calculator

import (
	_ "embed"

	"github.com/alanjm0532/godock/internal/app/entity"
)

//go:embed assets/calculator.png
var calculatorIcon []byte

func icon() entity.Icon {
	return entity.DataIcon(calculatorIcon)
}
