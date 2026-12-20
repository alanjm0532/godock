package constants

const (
	AppName         = "GoDock"
	WindowTitle     = AppName
	PlatformDarwin  = "darwin"
	PlatformWindows = "windows"
	PlatformLinux   = "linux"

	ShortcutCmdOrCtrl   = "CmdOrCtrl+"
	ShortcutCmd         = "Cmd+"
	ShortcutCtrl        = "Ctrl+"
	ShortcutAlt         = "Alt+"
	ShortcutShift       = "Shift+"
	ShortcutCmdSymbol   = "⌘"
	ShortcutCtrlSymbol  = "⌃"
	ShortcutAltSymbol   = "⌥"
	ShortcutShiftSymbol = "⇧"
	KeySpace            = "Space"

	ToggleShortcut         = ShortcutAlt + ShortcutShift + KeySpace
	ToggleShortcutFallback = ShortcutCmdOrCtrl + ShortcutAlt + ShortcutShift + KeySpace
)
