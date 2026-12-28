//go:build !darwin

package safari

import "github.com/alanjm0532/godock/internal/plugins/bookmarks/model"

func Load() []model.Bookmark { return nil }
