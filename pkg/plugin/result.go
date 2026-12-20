package plugin

// Result is the data rendered by the host window. Key is a stable identifier
// chosen by the plugin and is unique within that plugin's results. Payload is
// private plugin data passed back unchanged when an action is executed.
type Result struct {
	Key      string
	PluginID string
	Title    string
	Subtitle string
	Icon     Icon
	Score    float64
	Actions  []Action
	Payload  map[string]any
}
