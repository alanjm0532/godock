package plugin

// DisplayMode controls how a result is laid out in the host window.
type DisplayMode uint8

const (
	// DisplayModeTwoLine shows the title and subtitle on separate lines.
	DisplayModeTwoLine DisplayMode = 0
	// DisplayModeSingleLine shows only the title on one line.
	DisplayModeSingleLine DisplayMode = 1
)

// Display contains the fields used to render a result.
type Display struct {
	Mode     DisplayMode
	Title    string
	Subtitle string
	Icon     Icon
}

// Result is the data rendered by the host window. ID is the plugin's result
// identifier. UniqueKey is the required stable plugin-defined identity used to decide when
// two results represent the same item. Index is the zero-based position used to
// order results within a search. Executable marks whether the host can execute
// the result's primary operation. Payload is private plugin data passed back
// unchanged when the result is executed.
type Result struct {
	ID         string
	UniqueKey  string
	PluginID   string
	Display    Display
	Index      int
	Executable bool
	Payload    any
}

// PayloadAs reads a plugin-owned payload with a compile-time type.
func PayloadAs[T any](result Result) (T, bool) {
	payload, ok := result.Payload.(T)
	return payload, ok
}
