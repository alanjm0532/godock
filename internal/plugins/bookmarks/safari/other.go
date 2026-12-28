//go:build !darwin

package safari

import (
	"github.com/alanjm0532/godock/internal/plugins/bookmarks/model"
	"github.com/alanjm0532/godock/internal/util"
)

func Load(*util.FileAccess) []model.Bookmark { return nil }
