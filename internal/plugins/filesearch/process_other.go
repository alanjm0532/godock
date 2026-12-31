//go:build !windows

package filesearch

import "syscall"

func fdProcAttr() *syscall.SysProcAttr {
	return nil
}
