//go:build !darwin

package access

type Permissions struct{}

func (*Permissions) Initialize(func(), func()) {}
func (*Permissions) Settings(func() bool)      {}
func (*Permissions) Dialog()                   {}
func (*Permissions) ShowDialog()               {}
