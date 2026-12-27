package locales

import (
	"embed"

	"github.com/egoist/mygo/i18n"
)

//go:embed *.json
var files embed.FS

// Catalog contains the text plugin messages.
var Catalog *i18n.Catalog

func init() {
	var err error
	Catalog, err = i18n.NewLibraryCatalog(files, "en", "text")
	if err != nil {
		panic(err)
	}
}
