//go:build darwin

package access

import (
	"log"

	appstyle "github.com/alanjm0532/godock/internal/style"
	"github.com/alanjm0532/godock/internal/util"
	"github.com/alanjm0532/godock/locales"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/permissionflow"
	"github.com/egoist/mygo/ui"
)

type Permissions struct {
	denied *ui.Signal[bool]
	open   *ui.Signal[bool]
}

func (p *Permissions) Initialize(refreshSearch, showSettings func()) {
	granted := checkFileAccess()
	util.SetFileAccess(granted)
	p.denied = ui.NewSignal(!granted)
	p.open = ui.NewSignal(!granted)
	mygo.App.OnDidBecomeActive(func() {
		granted := checkFileAccess()
		if !util.SetFileAccess(granted) {
			return
		}
		p.denied.Set(!granted)
		p.open.Set(!granted)
		refreshSearch()
		if !granted {
			showSettings()
		}
	})
}

func checkFileAccess() bool {
	status, err := permissionflow.Check(permissionflow.FullDiskAccess)
	if err != nil {
		log.Printf("check macOS Full Disk Access: %v", err)
		return false
	}
	return status == permissionflow.Granted
}

func (p *Permissions) ShowDialog() {
	if p.denied.Peek() {
		p.open.Set(true)
	}
}

func (p *Permissions) Settings(hasAffectedPlugins func() bool) {
	ui.Show(p.denied.Get, func() {
		ui.Row().Style(appstyle.SettingsItemRow).Children(func() {
			ui.Column().Style(appstyle.SettingsRowText).Children(func() {
				ui.Text(locales.Catalog.Say("fileAccess", nil)).Style(appstyle.SettingsLabel)
				ui.Text(locales.Catalog.Say("fileAccessDenied", nil)).Style(appstyle.SettingsDescription)
				ui.Show(hasAffectedPlugins, func() {
					ui.Text(locales.Catalog.Say("fileAccessPluginsInactive", nil)).Style(appstyle.SettingsDescription)
				})
			})
			ui.Button(locales.Catalog.Say("openFullDiskAccess", nil)).Style(appstyle.SettingsActionButton).OnClick(openFileAccessSettings)
		})
	})
}

func (p *Permissions) Dialog() {
	ui.Dialog(p.open, func(panel ui.Element) {
		title := locales.Catalog.Say("fileAccessDenied", nil)
		panel.Label(title)
		ui.Text(title).Style(appstyle.SettingsPermissionTitle)
		ui.Text(locales.Catalog.Say("fileAccessPluginsInactive", nil)).Style(appstyle.SettingsLabel)
		ui.Text(locales.Catalog.Say("fileAccessInstructions", nil)).Style(appstyle.SettingsDescription)
		ui.Row().Style(appstyle.SettingsPermissionActions).Children(func() {
			ui.Button(locales.Catalog.Say("fileAccessLater", nil)).OnClick(func() { p.open.Set(false) })
			ui.PrimaryButton(locales.Catalog.Say("openFullDiskAccess", nil)).OnClick(func() {
				p.open.Set(false)
				openFileAccessSettings()
			})
		})
	})
}

func openFileAccessSettings() {
	if err := permissionflow.OpenSettings(permissionflow.FullDiskAccess); err != nil {
		log.Printf("open macOS Full Disk Access settings: %v", err)
		ui.Current().Toast(err.Error())
	}
}
