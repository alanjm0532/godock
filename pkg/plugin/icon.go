package plugin

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
)

// IconKind identifies how the host should load a result icon.
type IconKind string

const (
	IconKindSystem IconKind = "system"
	IconKindFile   IconKind = "file"
	IconKindData   IconKind = "data"
)

// Icon describes an icon without exposing MyGo UI types to plugins. Data is
// encoded as base64 when an external plugin sends this value as JSON.
type Icon struct {
	Kind  IconKind
	Value string
	Data  []byte
}

func SystemIcon(path string) Icon {
	return Icon{Kind: IconKindSystem, Value: path}
}

func FileIcon(path string) Icon {
	return Icon{Kind: IconKindFile, Value: path}
}

func DataIcon(data []byte) Icon {
	return Icon{Kind: IconKindData, Data: append([]byte(nil), data...)}
}

func (i Icon) Empty() bool {
	return i.Kind == "" && i.Value == "" && len(i.Data) == 0
}

func (i Icon) Equal(other Icon) bool {
	return i.Kind == other.Kind && i.Value == other.Value && bytes.Equal(i.Data, other.Data)
}

// CacheKey keeps icon data out of the host cache key while distinguishing
// icons with the same kind and value.
func (i Icon) CacheKey() string {
	if len(i.Data) == 0 {
		return string(i.Kind) + "\x00" + i.Value
	}
	sum := sha256.Sum256(i.Data)
	return string(i.Kind) + "\x00" + i.Value + "\x00" + hex.EncodeToString(sum[:])
}
