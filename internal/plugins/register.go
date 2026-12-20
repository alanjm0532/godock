package plugins

import (
	"log"

	"github.com/alanjm0532/godock/internal/app"
	launcherplugin "github.com/alanjm0532/godock/internal/plugins/launcher"
)

// RegisterBuiltins registers first-party plugins during application startup.
func RegisterBuiltins(registry *app.Registry) {
	if err := registry.Register(launcherplugin.New()); err != nil {
		log.Printf("register launcher plugin: %v", err)
	}
}
