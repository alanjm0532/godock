package plugin

// Action is an operation the host can offer for a result.
type Action struct {
	ID       string
	Title    string
	Shortcut string
	Primary  bool
}

// ExecuteRequest asks the owning plugin to perform an action for a result.
type ExecuteRequest struct {
	Result   Result
	ActionID string
}
