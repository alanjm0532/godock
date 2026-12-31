package plugins

import (
	"log"

	"github.com/alanjm0532/godock/internal/app"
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
	"github.com/alanjm0532/godock/pkg/plugin"
)

var builtinPluginFactories = []func() plugin.Plugin{
	func() plugin.Plugin { return bookmarksplugin.New() },
	func() plugin.Plugin { return diffplugin.New() },
	func() plugin.Plugin { return filesearchplugin.New() },
	func() plugin.Plugin { return browserplugin.New() },
	func() plugin.Plugin { return calculatorplugin.New() },
	func() plugin.Plugin { return jsonformatterplugin.New() },
	func() plugin.Plugin { return launcherplugin.New() },
	func() plugin.Plugin { return requestplugin.New() },
	func() plugin.Plugin { return terminalplugin.New() },
	func() plugin.Plugin { return textplugin.New() },
	func() plugin.Plugin { return todoplugin.New() },
	func() plugin.Plugin { return webplugin.New() },
}

func RegisterBuiltins(registry *app.Registry) {
	for _, factory := range builtinPluginFactories {
		p := factory()
		if err := registry.Register(p); err != nil {
			log.Printf("register plugin %s: %v", p.Manifest().ID, err)
		}
	}
}
