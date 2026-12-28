//go:build !darwin

package access

import "github.com/egoist/mygo"

type Permissions struct{}

func (*Permissions) Initialize(*mygo.Window, func(), func()) {}
func (*Permissions) Settings()                               {}
func (*Permissions) Dialog(func() bool)                      {}
