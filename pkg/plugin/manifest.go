package plugin

// Manifest identifies a plugin and controls its default ordering.
type Manifest struct {
	ID          string
	Name        string
	Version     string
	Description string
	Icon        string
	Priority    int
	Enabled     bool
}
