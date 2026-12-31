//go:build darwin

package access

import (
	"context"
	"log"

	appstyle "github.com/alanjm0532/godock/internal/style"
	"github.com/alanjm0532/godock/internal/util"
	"github.com/alanjm0532/godock/locales"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/permissionflow"
	"github.com/egoist/mygo/ui"
)

type Permissions struct {
	denied        *ui.Signal[bool]
	open          *ui.Signal[bool]
	refreshSearch func()
	guideContext  context.Context
	guiding       bool
}

func (p *Permissions) Initialize(refreshSearch func()) {
	granted := checkFileAccess()
	util.SetFileAccess(granted)
	p.denied = ui.NewSignal(!granted)
	p.open = ui.NewSignal(false)
	p.refreshSearch = refreshSearch
	guideContext, cancelGuide := context.WithCancel(context.Background())
	p.guideContext = guideContext
	mygo.App.OnWillQuit(func(*mygo.QuitEvent) { cancelGuide() })
	mygo.App.OnDidBecomeActive(func() {
		p.updateFileAccess(checkFileAccess())
	})
}

func (p *Permissions) updateFileAccess(granted bool) {
	if !util.SetFileAccess(granted) {
		return
	}
	p.denied.Set(!granted)
	p.DismissDialog()
	p.refreshSearch()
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

func (p *Permissions) DismissDialog() {
	p.open.Set(false)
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
			ui.Button(locales.Catalog.Say("openFullDiskAccess", nil)).Style(appstyle.SettingsActionButton).OnClick(p.startFileAccessGuide)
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
			ui.Button(locales.Catalog.Say("fileAccessLater", nil)).OnClick(p.DismissDialog)
			ui.PrimaryButton(locales.Catalog.Say("openFullDiskAccess", nil)).OnClick(func() {
				p.DismissDialog()
				p.startFileAccessGuide()
			})
		})
	})
}

func (p *Permissions) startFileAccessGuide() {
	if p.guiding || !p.denied.Peek() {
		return
	}
	p.guiding = true
	current := ui.Current()
	ctx := p.guideContext
	go func() {
		status, err := permissionflow.Guide(ctx, permissionflow.FullDiskAccess, permissionflow.GuideOptions{})
		current.Post(func() {
			p.guiding = false
			if ctx.Err() != nil {
				return
			}
			if err != nil {
				log.Printf("guide macOS Full Disk Access: %v", err)
				current.Toast(err.Error())
				return
			}
			if status == permissionflow.Granted {
				p.updateFileAccess(true)
			}
		})
	}()
}
