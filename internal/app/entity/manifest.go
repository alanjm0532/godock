package entity

// Manifest identifies a entity and controls its search behavior and ordering.
type Manifest struct {
	ID                 string
	Name               string
	Description        string
	Priority           int // search result priority
	SettingsPriority   int // settings page card priority
	SearchEmptyQuery   bool
	SearchKeywords     []string
	SearchPrefixes     []string // also match when more text follows a complete prefix
	SearchByKeyword    bool     // call Search only when a name, keyword or prefix matches
	SupportsTabPress   bool     // handle Tab when a result from this plugin is selected
	DisabledByDefault  bool
	RequiresFileAccess bool
}
