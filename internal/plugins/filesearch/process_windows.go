package filesearch

import "syscall"

const createNoWindow = 0x08000000 // CREATE_NO_WINDOW

func fdProcAttr() *syscall.SysProcAttr {
	// A new console can take focus and cause the launcher to hide.
	return &syscall.SysProcAttr{CreationFlags: createNoWindow}
}
