// Package engine provides a high-performance fuzzy search engine for Appman catalog entries.
package engine

import (
	"context"
	"time"

	"appman/types"
)

// CacheMode specifies the caching strategy for the search index.
type CacheMode int

const (
	// CacheModeMemory stores the index only in memory.
	CacheModeMemory CacheMode = iota
	// CacheModeFile stores the index in a MessagePack file on disk.
	CacheModeFile
	// CacheModeDisabled disables caching entirely.
	CacheModeDisabled
)

// ScoringWeights controls the ranking algorithm weights.
type ScoringWeights struct {
	// ExactMatch boost for exact name/ID match.
	ExactMatch float64
	// PrefixMatch boost for prefix match on name.
	PrefixMatch float64
	// Substring boost for substring match.
	Substring float64
	// Fuzzy weight for normalized edit distance similarity.
	Fuzzy float64
	// CategoryMatch boost when query matches a category.
	CategoryMatch float64
	// FieldWeights per-field importance multipliers.
	FieldWeights map[string]float64
}

// DefaultScoringWeights returns the default scoring configuration.
func DefaultScoringWeights() ScoringWeights {
	return ScoringWeights{
		ExactMatch:    100,
		PrefixMatch:   50,
		Substring:     20,
		Fuzzy:         30,
		CategoryMatch: 15,
		FieldWeights: map[string]float64{
			"name":       1.0,
			"id":         0.8,
			"summary":    0.5,
			"category":   0.3,
			"maintainer": 0.2,
		},
	}
}

// EngineOptions configures the search engine behavior.
type EngineOptions struct {
	// ScoringWeights for ranking (nil uses defaults).
	ScoringWeights *ScoringWeights
	// CacheMode for index persistence.
	CacheMode CacheMode
	// CachePath for file-based cache (required if CacheModeFile).
	CachePath string
	// IndexVersion for cache invalidation (hash of source data).
	IndexVersion string
	// MaxCandidates limits the candidate set size for scoring.
	MaxCandidates int
	// EnableFuzzy enables fuzzy matching (edit distance).
	EnableFuzzy bool
}

// SearchOptions configures a single search query.
type SearchOptions struct {
	// Query string to search for.
	Query string
	// Limit maximum number of results to return.
	Limit int
	// Filter expression (e.g., "category:utility category:network").
	Filter string
	// Fields to search (name, id, summary, category, maintainer).
	Fields []string
	// EnableFuzzy overrides engine-level fuzzy setting.
	EnableFuzzy *bool
	// MinScore minimum score threshold (0-100).
	MinScore float64
	// Diversify enables result diversification using MMR.
	Diversify bool
	// Context for cancellation (nil uses context.Background).
	Context context.Context
}

// StreamingResult holds the channel and cancellation function for streaming searches.
type StreamingResult struct {
	Results <-chan ScoredEntry
	Cancel  context.CancelFunc
}

// ScoredEntry represents a search result with its score.
type ScoredEntry struct {
	Entry   *types.AppmanIndex
	Score   float64
	Matches []FieldMatch // which fields matched and how
}

// FieldMatch describes a match in a specific field.
type FieldMatch struct {
	Field     string  // field name
	Score     float64 // field-specific score
	MatchType string  // "exact", "prefix", "substring", "fuzzy", "category"
}

// SearchResult contains the results of a search operation.
type SearchResult struct {
	Entries    []ScoredEntry
	TotalHits     int
	// CatalogTotal is the full catalog size (all indexed apps).
	CatalogTotal  int
	SearchTime time.Duration
	FromCache  bool
}

// Suggestion represents a single autocomplete suggestion.
type Suggestion struct {
	Text        string // The suggestion text
	Type        string // Type: "name", "id", "category", "maintainer", "expanded", "trigram", "correction"
	Score       int    // Relevance score (higher = better)
	Description string // Human-readable description
}

// ScoredResult is an internal result during scoring.
type ScoredResult struct {
	Idx   int
	Score float64
}

// SearchEngine is the main search interface.
type SearchEngine struct {
	index         *SearchIndex
	scorer        *Scorer
	filter        *FilterEngine
	cache         *Cache
	opts          EngineOptions
	queryExpander *QueryExpander
	suggester     *SuggestionEngine
	analytics     *SearchAnalytics
}

// FilterNode represents a node in the filter AST.
type FilterNode interface {
	Evaluate(idx *SearchIndex) *BitSet
}

// FilterOp represents a filter operation type.
type FilterOp int

const (
	FilterOpContains FilterOp = iota
	FilterOpEquals
	FilterOpPrefix
	FilterOpRegex
)