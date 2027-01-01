package entity

import "github.com/google/uuid"

// SearchRequest identifies one search session. A entity should stop promptly
// when the context is canceled because the user entered a new query.
type SearchRequest struct {
	Query             string
	RequestID         uuid.UUID
	Limit             int
	KeywordMatch      bool
	SearchPrefixMatch bool
}

// ExecuteRequest asks the owning entity to perform a result's primary operation.
type ExecuteRequest struct {
	Result Result
}

// TabPressRequest contains the search field's text and the selected result.
type TabPressRequest struct {
	Query  string
	Result Result
}
