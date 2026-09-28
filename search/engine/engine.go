// Package engine provides a high-performance fuzzy search engine for Appman catalog entries.
package engine

// NewSearchEngine creates a new search engine with the given options.
func NewSearchEngine(opts EngineOptions) *SearchEngine {
	if opts.MaxCandidates <= 0 {
		opts.MaxCandidates = 1000
	}

	var cache *Cache
	if opts.CacheMode != CacheModeDisabled {
		cache = NewCache(opts.CacheMode, opts.CachePath, opts.IndexVersion)
	}

	// Dereference ScoringWeights pointer if provided
	var weights ScoringWeights
	if opts.ScoringWeights != nil {
		weights = *opts.ScoringWeights
	}

	e := &SearchEngine{
		opts:           opts,
		cache:          cache,
		queryExpander:  NewQueryExpander(),
		analytics:      NewSearchAnalytics(),
	}

	// Try to load from cache
	if cache != nil {
		if idx, fromCache, err := cache.Load(); err == nil && fromCache && idx != nil {
			e.index = idx
			e.scorer = NewScorer(weights, idx)
			e.filter = NewFilterEngine(idx)
			e.suggester = NewSuggestionEngine(idx, e.queryExpander)
			// Cache hit - index is ready
			return e
		}
	}

	return e
}