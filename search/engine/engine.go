// Package engine provides a high-performance fuzzy search engine for Appman catalog entries.
package engine

// NewSearchEngine creates a new search engine with the given options.
func NewSearchEngine(opts EngineOptions) *SearchEngine {
	if opts.MaxCandidates <= 0 {
		opts.MaxCandidates = 1000
	}

	e := &SearchEngine{
		opts:          opts,
		queryExpander: NewQueryExpander(),
		analytics:     NewSearchAnalytics(),
	}

	return e
}
