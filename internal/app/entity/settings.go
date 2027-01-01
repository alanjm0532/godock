package entity

import "encoding/json"

// SettingsLoader receives the JSON object stored under the entity's key.
// Plugins that do not persist settings can omit this interface.
type SettingsLoader interface {
	LoadSettings(json.RawMessage) error
}

// SettingsContext gives a entity-owned settings view access to host actions.
// Save persists the entity's current settings when a control changes.
// Refresh asks the host to rerun the current search query.
type SettingsContext struct {
	Save    func()
	Refresh func()
}

// SettingsView lets a entity render its own settings controls in the host's
// settings window. The method is called while the settings view is being
// built, so plugins can use the normal MyGo UI APIs.
type SettingsView interface {
	RenderSettings(SettingsContext)
}

// SettingsSaver provides the value written under the entity's storage key.
// It is usually implemented together with SettingsLoader and SettingsView.
type SettingsSaver interface {
	SettingsData() (any, error)
}

// SettingsWriter receives a function for persisting a snapshot under the
// entity's own key when an action outside the settings window needs it.
type SettingsWriter interface {
	SetSettingsWriter(write func(value any) error)
}

// SettingsTimer lets a entity schedule its own settings persistence.
type SettingsTimer interface {
	StartSettingsTimer(func())
	StopSettingsTimer()
}

type KeywordSettingsProvider interface {
	KeywordSettingsEntries() []KeywordSettingsEntry
}

type KeywordSettingsEntry struct {
	ID           string
	Name         string
	LoadKeywords func() []string
	SaveKeywords func([]string) error
}
