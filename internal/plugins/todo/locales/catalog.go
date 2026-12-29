package locales

import (
	"embed"

	"github.com/egoist/mygo/i18n"
)

//go:embed *.json
var files embed.FS

var Catalog *i18n.Catalog

func init() {
	var err error
	Catalog, err = i18n.NewLibraryCatalog(files, "en", "todo")
	if err != nil {
		panic(err)
	}
}

func Message(key string) string {
	return Catalog.Say(key, nil)
}

func Format(key string, args map[string]any) string {
	return Catalog.Say(key, args)
}
