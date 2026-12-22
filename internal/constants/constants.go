package constants

const (
	AppName         = "GoDock"
	AppIdentifier   = "com.alanjm0532.godock"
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

	ToggleShortcut         = ShortcutAlt + "Q"
	ToggleShortcutFallback = ShortcutCmdOrCtrl + ShortcutAlt + ShortcutShift + KeySpace
)
