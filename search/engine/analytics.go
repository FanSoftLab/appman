// Package engine provides search analytics and telemetry for continuous improvement.
package engine

import (
	"sync"
	"time"
)

// SearchAnalytics tracks search metrics for continuous improvement.
type SearchAnalytics struct {
	mu sync.RWMutex

	// Query metrics
	totalQueries      uint64
	queriesByTerm     map[string]uint64
	queriesNoResults  uint64
	queriesWithClicks uint64

	// Performance metrics
	totalSearchTime   time.Duration
	cacheHits         uint64
	cacheMisses       uint64

	// Result quality metrics
	avgResultsPerQuery float64
	clickPositions     []int // position of clicked results (0-indexed)

	// Category filter usage
	filterUsage map[string]uint64

	// Suggestion metrics
	suggestionRequests uint64
	suggestionClicks   uint64
}

// NewSearchAnalytics creates a new analytics tracker.
func NewSearchAnalytics() *SearchAnalytics {
	return &SearchAnalytics{
		queriesByTerm:  make(map[string]uint64),
		filterUsage:    make(map[string]uint64),
		clickPositions: make([]int, 0),
	}
}

// RecordQuery records a search query.
func (a *SearchAnalytics) RecordQuery(query string, resultCount int, searchTime time.Duration, fromCache bool) {
	a.mu.Lock()
	defer a.mu.Unlock()

	a.totalQueries++
	a.totalSearchTime += searchTime
	a.avgResultsPerQuery = (a.avgResultsPerQuery*float64(a.totalQueries-1) + float64(resultCount)) / float64(a.totalQueries)

	if fromCache {
		a.cacheHits++
	} else {
		a.cacheMisses++
	}

	if query != "" {
		a.queriesByTerm[query]++
	}

	if resultCount == 0 {
		a.queriesNoResults++
	}
}

// RecordClick records a result click.
func (a *SearchAnalytics) RecordClick(position int) {
	a.mu.Lock()
	defer a.mu.Unlock()

	a.queriesWithClicks++
	a.clickPositions = append(a.clickPositions, position)
}

// RecordFilterUsage records category filter usage.
func (a *SearchAnalytics) RecordFilterUsage(filter string) {
	a.mu.Lock()
	defer a.mu.Unlock()

	if filter != "" {
		a.filterUsage[filter]++
	}
}

// RecordSuggestionRequest records a suggestion request.
func (a *SearchAnalytics) RecordSuggestionRequest() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.suggestionRequests++
}

// RecordSuggestionClick records a suggestion click.
func (a *SearchAnalytics) RecordSuggestionClick() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.suggestionClicks++
}

// GetStats returns current analytics statistics.
func (a *SearchAnalytics) GetStats() AnalyticsStats {
	a.mu.RLock()
	defer a.mu.RUnlock()

	var avgSearchTime time.Duration
	if a.totalQueries > 0 {
		avgSearchTime = a.totalSearchTime / time.Duration(a.totalQueries)
	}

	var avgClickPosition float64
	if len(a.clickPositions) > 0 {
		sum := 0
		for _, pos := range a.clickPositions {
			sum += pos
		}
		avgClickPosition = float64(sum) / float64(len(a.clickPositions))
	}

	// Top queries
	type kv struct {
		Key   string
		Value uint64
	}
	var topQueries []kv
	for k, v := range a.queriesByTerm {
		topQueries = append(topQueries, kv{k, v})
	}
	// Sort by count descending (simple bubble sort for small n)
	for i := 0; i < len(topQueries)-1; i++ {
		for j := i + 1; j < len(topQueries); j++ {
			if topQueries[i].Value < topQueries[j].Value {
				topQueries[i], topQueries[j] = topQueries[j], topQueries[i]
			}
		}
	}
	if len(topQueries) > 20 {
		topQueries = topQueries[:20]
	}

	// Convert to struct slice
	topQueriesStruct := make([]struct {
		Key   string
		Value uint64
	}, len(topQueries))
	for i, q := range topQueries {
		topQueriesStruct[i] = struct {
			Key   string
			Value uint64
		}{Key: q.Key, Value: q.Value}
	}

	// Top filters
	var topFilters []kv
	for k, v := range a.filterUsage {
		topFilters = append(topFilters, kv{k, v})
	}
	for i := 0; i < len(topFilters)-1; i++ {
		for j := i + 1; j < len(topFilters); j++ {
			if topFilters[i].Value < topFilters[j].Value {
				topFilters[i], topFilters[j] = topFilters[j], topFilters[i]
			}
		}
	}
	if len(topFilters) > 10 {
		topFilters = topFilters[:10]
	}

	// Convert to struct slice
	topFiltersStruct := make([]struct {
		Key   string
		Value uint64
	}, len(topFilters))
	for i, f := range topFilters {
		topFiltersStruct[i] = struct {
			Key   string
			Value uint64
		}{Key: f.Key, Value: f.Value}
	}

	return AnalyticsStats{
		TotalQueries:       a.totalQueries,
		QueriesNoResults:   a.queriesNoResults,
		QueriesWithClicks:  a.queriesWithClicks,
		AvgSearchTime:      avgSearchTime,
		CacheHitRate:       float64(a.cacheHits) / float64(maxInt(int(a.cacheHits+a.cacheMisses), 1)),
		AvgResultsPerQuery: a.avgResultsPerQuery,
		AvgClickPosition:   avgClickPosition,
		TopQueries:         topQueriesStruct,
		TopFilters:         topFiltersStruct,
		SuggestionCTR:      float64(a.suggestionClicks) / float64(maxInt(int(a.suggestionRequests), 1)),
	}
}

// AnalyticsStats holds aggregated analytics data.
type AnalyticsStats struct {
	TotalQueries       uint64
	QueriesNoResults   uint64
	QueriesWithClicks  uint64
	AvgSearchTime      time.Duration
	CacheHitRate       float64
	AvgResultsPerQuery float64
	AvgClickPosition   float64
	TopQueries         []struct {
		Key   string
		Value uint64
	}
	TopFilters []struct {
		Key   string
		Value uint64
	}
	SuggestionCTR float64
}

// Reset clears all analytics data.
func (a *SearchAnalytics) Reset() {
	a.mu.Lock()
	defer a.mu.Unlock()

	a.totalQueries = 0
	a.queriesByTerm = make(map[string]uint64)
	a.queriesNoResults = 0
	a.queriesWithClicks = 0
	a.totalSearchTime = 0
	a.cacheHits = 0
	a.cacheMisses = 0
	a.avgResultsPerQuery = 0
	a.clickPositions = a.clickPositions[:0]
	a.filterUsage = make(map[string]uint64)
	a.suggestionRequests = 0
	a.suggestionClicks = 0
}