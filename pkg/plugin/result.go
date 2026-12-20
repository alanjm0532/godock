package plugin

import "math"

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
// two results represent the same item. Payload is private plugin data passed
// back unchanged when an action is executed.
type Result struct {
	ID        string
	UniqueKey string
	PluginID  string
	Display   Display
	Score     float64
	Action    Action
	Payload   any
}

const (
	scoreScale   = 1_000_000
	scoreBits    = 32
	priorityBits = 16
)

// ScoreWithPriority combines a plugin result score and its manifest priority.
// Plugins should use this when creating a result so the host can sort results
// using the generated score alone.
func ScoreWithPriority(scoreValue float64, priorityValue int) float64 {
	score := int64(math.Round(scoreValue * scoreScale))
	maxScore := int64(1<<(scoreBits-1)) - 1
	minScore := -int64(1 << (scoreBits - 1))
	score = max(min(score, maxScore), minScore)

	maxPriority := (1 << (priorityBits - 1)) - 1
	minPriority := -(1 << (priorityBits - 1))
	priority := max(min(priorityValue, maxPriority), minPriority)

	scorePart := uint64(score - minScore)
	priorityPart := uint64(priority - minPriority)
	return float64((scorePart << priorityBits) | priorityPart)
}

// PayloadAs reads a plugin-owned payload with a compile-time type.
func PayloadAs[T any](result Result) (T, bool) {
	payload, ok := result.Payload.(T)
	return payload, ok
}
