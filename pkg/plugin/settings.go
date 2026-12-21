package plugin

import "encoding/json"

// SettingsLoader receives the JSON object stored under the plugin's key.
// Plugins that do not persist settings can omit this interface.
type SettingsLoader interface {
	LoadSettings(json.RawMessage) error
}
