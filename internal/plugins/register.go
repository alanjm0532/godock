package plugins

import (
	"log"

	"github.com/alanjm0532/godock/internal/app"
	calculatorplugin "github.com/alanjm0532/godock/internal/plugins/calculator"
	launcherplugin "github.com/alanjm0532/godock/internal/plugins/launcher"
)

// RegisterBuiltins registers first-party plugins during application startup.
func RegisterBuiltins(registry *app.Registry) {
	if err := registry.Register(calculatorplugin.New()); err != nil {
		log.Printf("register calculator plugin: %v", err)
	}
	if err := registry.Register(launcherplugin.New()); err != nil {
		log.Printf("register launcher plugin: %v", err)
	}
}
