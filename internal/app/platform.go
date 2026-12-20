package app

import (
	"strings"

	"github.com/alanjm0532/godock/internal/constants"
	"github.com/alanjm0532/godock/internal/util"
)

// keys spells a shortcut as the platform does: ⌥Space on macOS.
func keys(shortcut string) string {
	if !util.IsDarwin() {
		return shortcut
	}
	return strings.NewReplacer(constants.ShortcutCmdOrCtrl, "⌘", constants.ShortcutCmd, "⌘", constants.ShortcutCtrl, "⌃", constants.ShortcutAlt, "⌥", constants.ShortcutShift, "⇧").Replace(shortcut)
}
