package util

import (
	"runtime"
	"strings"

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

// Keys spells a shortcut using the platform's native modifier symbols.
func Keys(shortcut string) string {
	if !IsDarwin() {
		return shortcut
	}
	return strings.NewReplacer(
		constants.ShortcutCmdOrCtrl, constants.ShortcutCmdSymbol,
		constants.ShortcutCmd, constants.ShortcutCmdSymbol,
		constants.ShortcutCtrl, constants.ShortcutCtrlSymbol,
		constants.ShortcutAlt, constants.ShortcutAltSymbol,
		constants.ShortcutShift, constants.ShortcutShiftSymbol,
	).Replace(shortcut)
}
