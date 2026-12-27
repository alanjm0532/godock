package app

import (
	"log"

	"github.com/alanjm0532/godock/locales"
	"github.com/egoist/mygo"
)

func (l *App) setTrayMenu() {
	quit := &mygo.MenuItem{Role: mygo.RoleQuit}
	menu := mygo.NewMenu([]*mygo.MenuItem{
		{Label: locales.OpenLauncher(), Accelerator: l.shortcut.Peek(), Click: func(*mygo.MenuItem, *mygo.Window) { l.Show() }},
		{Label: locales.OpenSettings(), Click: func(*mygo.MenuItem, *mygo.Window) { l.OpenSettings() }},
		mygo.Separator(),
		quit,
	})
	quit.SetAccelerator("")
	l.tray.SetMenu(menu)
}

func (l *App) setUpTray() {
	var err error
	icon, template := trayIcon()
	l.tray, err = mygo.NewTray(mygo.TrayOptions{Icon: icon, IconIsTemplate: template, ToolTip: locales.TrayToolTip()})
	if err != nil {
		log.Print("no tray icon: ", err)
		return
	}

	l.setTrayMenu()
	mygo.App.OnLocaleChanged(func(string) {
		l.tray.SetToolTip(locales.TrayToolTip())
		l.setTrayMenu()
	})

	mygo.App.OnWillQuit(func(*mygo.QuitEvent) { l.tray.Destroy() })
}
