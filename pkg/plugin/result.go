package plugin

// Result is the data rendered by the host window. Payload is private to the
// plugin and is passed back unchanged when an action is executed.
type Result struct {
	ID       string
	PluginID string
	Kind     string
	Title    string
	Subtitle string
	Icon     string
	Group    string
	Score    float64
	Actions  []Action
	Payload  map[string]any
}
