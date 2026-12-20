// Package plugin defines the protocol between GoDock and search plugins.
package plugin

import "context"

// Plugin contributes results to the GoDock search window and handles actions
// selected by the user.
type Plugin interface {
	Manifest() Manifest
	Search(context.Context, SearchRequest, ResultSink) error
	Execute(context.Context, ExecuteRequest) error
}

// ResultSink receives results while a plugin is still searching. Plugins may
// emit results in any order and may update or remove an emitted result.
type ResultSink interface {
	Add(Result)
	Update(Result)
	Remove(resultID string)
}
