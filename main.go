package main

import (
	"log"

	"github.com/alanjm0532/godock/internal/app"
	"github.com/alanjm0532/godock/internal/constants"
	"github.com/alanjm0532/godock/internal/plugins"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"
)

func main() {
	if !mygo.App.RequestSingleInstanceLock() {
		return // the running launcher shows itself (OnSecondInstance)
	}
	registry := app.NewRegistry()
	plugins.RegisterBuiltins(registry)
	l := app.New(registry)
	mygo.Use(updater.Plugin)
	mygo.App.SetName(constants.AppName)
	// No Dock icon or app switcher entry (macOS): a bundle says so with
	// LSUIElement in mygo.config.ts' macos.infoPlist, from the start.
	mygo.App.SetActivationPolicy(mygo.ActivationPolicyAccessory)
	mygo.App.OnWindowAllClosed(func() {}) // keep running without windows
	mygo.App.OnSecondInstance(func([]string, string) { l.Show() })
	mygo.App.WhenReady(l.Ready)
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
