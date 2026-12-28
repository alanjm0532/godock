//go:build !darwin

package app

func (*App) initializePermissions() {}
func (*App) permissionSettings()    {}
func (*App) permissionDialog()      {}
