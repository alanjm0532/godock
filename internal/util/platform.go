package util

import (
	"runtime"

	"github.com/alanjm0532/godock/internal/constants"
)

func IsDarwin() bool {
	return runtime.GOOS == constants.PlatformDarwin
}

func IsWindows() bool {
	return runtime.GOOS == constants.PlatformWindows
}

func IsLinux() bool {
	return runtime.GOOS == constants.PlatformLinux
}
