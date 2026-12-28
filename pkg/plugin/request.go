package plugin

import "github.com/google/uuid"

// SearchRequest identifies one search session. A plugin should stop promptly
// when the context is canceled because the user entered a new query.
type SearchRequest struct {
	Query             string
	RequestID         uuid.UUID
	Limit             int
	KeywordMatch      bool
	SearchPrefixMatch bool
}

// ExecuteRequest asks the owning plugin to perform a result's primary operation.
type ExecuteRequest struct {
	Result Result
}
