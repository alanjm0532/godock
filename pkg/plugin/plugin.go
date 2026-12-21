// Package plugin defines the protocol between GoDock and search plugins.
package plugin

import "context"

// Plugin contributes results to the GoDock search window and handles actions
// selected by the user.
type Plugin interface {
	Manifest() Manifest
	Search(context.Context, SearchRequest) ([]Result, error)
	Execute(context.Context, ExecuteRequest) error
}
