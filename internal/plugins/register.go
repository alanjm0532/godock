package plugins

import (
	"log"

	"github.com/alanjm0532/godock/internal/app"
	"github.com/alanjm0532/godock/internal/app/entity"
	bookmarksplugin "github.com/alanjm0532/godock/internal/plugins/bookmarks"
	browserplugin "github.com/alanjm0532/godock/internal/plugins/browser"
	calculatorplugin "github.com/alanjm0532/godock/internal/plugins/calculator"
	diffplugin "github.com/alanjm0532/godock/internal/plugins/diff"
	filesearchplugin "github.com/alanjm0532/godock/internal/plugins/filesearch"
	jsonformatterplugin "github.com/alanjm0532/godock/internal/plugins/jsonformatter"
	launcherplugin "github.com/alanjm0532/godock/internal/plugins/launcher"
	requestplugin "github.com/alanjm0532/godock/internal/plugins/request"
	terminalplugin "github.com/alanjm0532/godock/internal/plugins/terminal"
	textplugin "github.com/alanjm0532/godock/internal/plugins/text"
	todoplugin "github.com/alanjm0532/godock/internal/plugins/todo"
	webplugin "github.com/alanjm0532/godock/internal/plugins/web"
)

var builtinPluginFactories = []func() entity.Plugin{
	func() entity.Plugin { return bookmarksplugin.New() },
	func() entity.Plugin { return diffplugin.New() },
	func() entity.Plugin { return filesearchplugin.New() },
	func() entity.Plugin { return browserplugin.New() },
	func() entity.Plugin { return calculatorplugin.New() },
	func() entity.Plugin { return jsonformatterplugin.New() },
	func() entity.Plugin { return launcherplugin.New() },
	func() entity.Plugin { return requestplugin.New() },
	func() entity.Plugin { return terminalplugin.New() },
	func() entity.Plugin { return textplugin.New() },
	func() entity.Plugin { return todoplugin.New() },
	func() entity.Plugin { return webplugin.New() },
}

func RegisterBuiltins(registry *app.Registry) {
	for _, factory := range builtinPluginFactories {
		p := factory()
		if err := registry.Register(p); err != nil {
			log.Printf("register entity %s: %v", p.Manifest().ID, err)
		}
	}
}
