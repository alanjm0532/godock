package plugins

import (
	"log"

	"github.com/alanjm0532/godock/internal/app"
	browserplugin "github.com/alanjm0532/godock/internal/plugins/browser"
	calculatorplugin "github.com/alanjm0532/godock/internal/plugins/calculator"
	diffplugin "github.com/alanjm0532/godock/internal/plugins/diff"
	jsonformatterplugin "github.com/alanjm0532/godock/internal/plugins/jsonformatter"
	launcherplugin "github.com/alanjm0532/godock/internal/plugins/launcher"
	recentfilesplugin "github.com/alanjm0532/godock/internal/plugins/recentfiles"
	requestplugin "github.com/alanjm0532/godock/internal/plugins/request"
	"github.com/alanjm0532/godock/pkg/plugin"
)

var builtinPluginFactories = []func() plugin.Plugin{
	func() plugin.Plugin { return diffplugin.New() },
	func() plugin.Plugin { return browserplugin.New() },
	func() plugin.Plugin { return calculatorplugin.New() },
	func() plugin.Plugin { return jsonformatterplugin.New() },
	func() plugin.Plugin { return requestplugin.New() },
	func() plugin.Plugin { return launcherplugin.New() },
	func() plugin.Plugin { return recentfilesplugin.New() },
}

func RegisterBuiltins(registry *app.Registry) {
	for _, factory := range builtinPluginFactories {
		p := factory()
		if err := registry.Register(p); err != nil {
			log.Printf("register plugin %s: %v", p.Manifest().ID, err)
		}
	}
}
