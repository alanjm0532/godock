package plugin

// SearchRequest identifies one search session. A plugin should stop promptly
// when the context is canceled because the user entered a new query.
type SearchRequest struct {
	Query     string
	RequestID string
	Limit     int
	Locale    string
}
