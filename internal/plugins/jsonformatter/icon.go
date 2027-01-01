package jsonformatter

import (
	_ "embed"

	"github.com/alanjm0532/godock/internal/app/entity"
)

//go:embed assets/jsonformatter.png
var jsonFormatterIcon []byte

func icon() entity.Icon {
	return entity.DataIcon(jsonFormatterIcon)
}
