package plugin

import (
	"cmp"
	"math"
)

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
// two results represent the same item. Executable marks whether the host can
// execute the result's primary operation. Payload is private plugin data passed
// back unchanged when the result is executed.
type Result struct {
	ID         string
	UniqueKey  string
	PluginID   string
	Display    Display
	Score      float64
	Executable bool
	Payload    any
}

const (
	scoreScale   = 1_000_000
	scoreBits    = 32
	priorityBits = 16

	minScore    = -(1 << (scoreBits - 1))
	maxScore    = (1 << (scoreBits - 1)) - 1
	minPriority = -(1 << (priorityBits - 1))
	maxPriority = (1 << (priorityBits - 1)) - 1
)

// ScoreWithPriority combines a plugin result score and its manifest priority.
// Plugins should use this when creating a result so the host can sort results
// using the generated score alone. NaN scores are treated as the minimum score.
func ScoreWithPriority(scoreValue float64, priorityValue int) float64 {
	scaledScore := math.Round(scoreValue * scoreScale)
	if math.IsNaN(scaledScore) {
		scaledScore = minScore
	}
	score := int64(clamp(scaledScore, minScore, maxScore))
	priority := clamp(int64(priorityValue), int64(minPriority), int64(maxPriority))

	scorePart := score - minScore
	priorityPart := priority - int64(minPriority)
	return float64((scorePart << priorityBits) | priorityPart)
}

func clamp[T cmp.Ordered](value, lower, upper T) T {
	return max(min(value, upper), lower)
}

// PayloadAs reads a plugin-owned payload with a compile-time type.
func PayloadAs[T any](result Result) (T, bool) {
	payload, ok := result.Payload.(T)
	return payload, ok
}
