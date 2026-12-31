package constants

const (
	AppName         = "GoDock"
	AppIdentifier   = "com.alanjm0532.godock"
	GitHubURL       = "https://github.com/alanjm0532/godock"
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

	ToggleShortcut = ShortcutAlt + "Q"
)

const (
	BookmarksPluginID     = "bookmarks"
	BrowserPluginID       = "browser"
	CalculatorPluginID    = "calculator"
	DiffPluginID          = "diff"
	FileSearchPluginID    = "filesearch"
	JSONFormatterPluginID = "jsonformatter"
	LauncherPluginID      = "launcher"
	RequestPluginID       = "request"
	TerminalPluginID      = "terminal"
	TextPluginID          = "text"
	TodoPluginID          = "todo"
	WebPluginID           = "webplugins"
)

const (
	CalculatorPriority    = 200
	DiffPriority          = 200
	FileSearchPriority    = 130
	JSONFormatterPriority = 180
	RequestPriority       = 175
	TerminalPriority      = 165
	WebPriority           = 170
	TextPriority          = 160
	TodoPriority          = 155
	BrowserPriority       = 150
	BookmarksPriority     = 125
	LauncherPriority      = 100
)

const (
	WebSettingsPriority           = 600
	BrowserSettingsPriority       = 525
	BookmarksSettingsPriority     = 500
	TextSettingsPriority          = 475
	TodoSettingsPriority          = 325
	RequestSettingsPriority       = 450
	TerminalSettingsPriority      = 425
	JSONFormatterSettingsPriority = 400
	DiffSettingsPriority          = 300
	CalculatorSettingsPriority    = 200
	LauncherSettingsPriority      = 100
)
