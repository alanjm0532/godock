package util

import (
	"bytes"
	"encoding/json"
)

// FormatJSON indents JSON with two spaces or removes whitespace when compact is true.
func FormatJSON(text string, compact bool) (string, error) {
	var out bytes.Buffer
	var err error
	if compact {
		err = json.Compact(&out, []byte(text))
	} else {
		err = json.Indent(&out, []byte(text), "", "  ")
	}
	return out.String(), err
}
