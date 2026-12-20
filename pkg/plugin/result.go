package plugin

// Result is the data rendered by the host window. ID is the plugin's result
// identifier. UniqueKey is the required stable plugin-defined identity used to decide when
// two results represent the same item. Payload is private plugin data passed
// back unchanged when an action is executed.
type Result struct {
	ID        string
	UniqueKey string
	PluginID  string
	Title     string
	Subtitle  string
	Icon      Icon
	Score     float64
	Actions   []Action
	Payload   any
}

// PayloadAs reads a plugin-owned payload with a compile-time type.
func PayloadAs[T any](result Result) (T, bool) {
	payload, ok := result.Payload.(T)
	return payload, ok
}
