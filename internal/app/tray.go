package app

import (
	"log"

	"github.com/alanjm0532/godock/locales"
	"github.com/egoist/mygo"
)

func (l *Launcher) setTrayMenu() {
	menu := mygo.NewMenu([]*mygo.MenuItem{
		{Label: locales.OpenLauncher(), Accelerator: l.shortcut, Click: func(*mygo.MenuItem, *mygo.Window) { l.Show() }},
		mygo.Separator(),
		{Label: locales.OpenAtLogin(), Type: mygo.MenuItemCheckbox, ID: "login", Checked: mygo.App.OpenAtLogin(),
			Click: func(it *mygo.MenuItem, _ *mygo.Window) {
				if err := mygo.App.SetOpenAtLogin(it.Checked); err != nil {
					log.Print(err)
				}
			}},
		mygo.Separator(),
		{Role: mygo.RoleQuit},
	})
	l.tray.SetMenu(menu)
}

func (l *Launcher) setUpTray() {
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
