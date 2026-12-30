package main

import (
	"log"

	"github.com/alanjm0532/godock/internal/app"
	"github.com/alanjm0532/godock/internal/constants"
	"github.com/alanjm0532/godock/internal/plugins"
	"github.com/alanjm0532/godock/internal/util"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	util.PrepareDesktopEntryEnvironment()
	if !mygo.App.RequestSingleInstanceLock() {
		return nil // the running launcher shows itself (OnSecondInstance)
	}
	mygo.App.SetName(constants.AppName)
	cleanupLogging, err := util.Setup()
	if err != nil {
		log.Printf("init log err: %v", err)
	} else {
		defer cleanupLogging()
	}
	registry := app.NewRegistry()
	plugins.RegisterBuiltins(registry)
	l := app.New(registry)
	mygo.Use(updater.Plugin)
	// No Dock icon or app switcher entry (macOS): a bundle says so with
	// LSUIElement in mygo.config.ts' macos.infoPlist, from the start.
	mygo.App.SetActivationPolicy(mygo.ActivationPolicyAccessory)
	mygo.App.OnWindowAllClosed(func() {}) // keep running without windows
	mygo.App.OnSecondInstance(func([]string, string) { l.Show() })
	mygo.App.WhenReady(l.Ready)
	return mygo.App.Run()
}
