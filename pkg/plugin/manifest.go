package plugin

// Manifest identifies a plugin and controls its search behavior and ordering.
type Manifest struct {
	ID               string
	Name             string
	Version          string
	Description      string
	Icon             string
	Priority         int // search result priority
	SettingsPriority int // settings page card priority
	SearchEmptyQuery bool
}
