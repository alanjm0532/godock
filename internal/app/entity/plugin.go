// Package entity defines the protocol between GoDock and search plugins.
package entity

import "context"

// Plugin contributes results to the GoDock search window and handles actions
// selected by the user.
type Plugin interface {
	Manifest() Manifest
	Search(context.Context, SearchRequest) []Result
	Execute(context.Context, ExecuteRequest) error
}

// TabPressHandler handles Tab when a result from a plugin whose manifest sets
// SupportsTabPress is selected.
type TabPressHandler interface {
	OnTabPress(request TabPressRequest) TabPressResponse
}

type TabPressAction uint8

const (
	TabPressIgnored       TabPressAction = 0
	TabPressRefreshResult TabPressAction = 1
	TabPressCustomAction  TabPressAction = 2
	TabPressShowInline    TabPressAction = 3
)

// TabPressResponse tells the launcher how to handle the key.
type TabPressResponse struct {
	// Action defaults to TabPressIgnored, which lets Tab move focus.
	Action TabPressAction
	// Result replaces the selected row on TabPressRefreshResult.
	Result *Result
	// HideWindow hides the launcher before running a TabPressCustomAction.
	HideWindow bool
	// Run performs a TabPressCustomAction.
	Run func() error
	// Render builds MyGo UI below the selected row on TabPressShowInline.
	// A nil Render closes the inline view.
	Render func()
}
