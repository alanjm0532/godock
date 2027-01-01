package diff

import (
	_ "embed"

	"github.com/alanjm0532/godock/internal/app/entity"
)

//go:embed assets/diff.png
var diffIcon []byte

func icon() entity.Icon { return entity.DataIcon(diffIcon) }
