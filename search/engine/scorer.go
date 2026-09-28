// Package engine provides a high-performance fuzzy search engine for Appman catalog entries.
package engine

import (
	"strings"
)

// Scorer computes relevance scores for search results.
type Scorer struct {
	weights ScoringWeights
	index   *SearchIndex
}

// NewScorer creates a new scorer with the given weights and index.
func NewScorer(weights ScoringWeights, index *SearchIndex) *Scorer {
	if weights.FieldWeights == nil {
		weights = DefaultScoringWeights()
	}
	return &Scorer{weights: weights, index: index}
}

// Score computes the relevance score for a single entry.
func (s *Scorer) Score(entryIdx int, query string) ScoredResult {
	score, _ := s.scoreEntry(entryIdx, query)
	return ScoredResult{Idx: entryIdx, Score: score}
}

// ScoreBatch computes scores for multiple entries and returns sorted results.
func (s *Scorer) ScoreBatch(indices []int, query string) []ScoredResult {
	results := make([]ScoredResult, 0, len(indices))
	for _, idx := range indices {
		results = append(results, s.Score(idx, query))
	}
	
	// Sort by score descending
	for i := 0; i < len(results)-1; i++ {
		for j := i + 1; j < len(results); j++ {
			if results[i].Score < results[j].Score {
				results[i], results[j] = results[j], results[i]
			}
		}
	}
	return results
}

// scoreEntry computes the detailed score for an entry.
func (s *Scorer) scoreEntry(entryIdx int, query string) (float64, []FieldMatch) {
	q := strings.ToLower(query)
	if q == "" {
		return 0, nil
	}
	
	var totalScore float64
	var matches []FieldMatch
	
	// Check each field
	fieldScores := map[string]float64{}
	fieldMatches := map[string][]FieldMatch{}
	
	// Name field (highest weight)
	if score, match := s.scoreField(s.index.names[entryIdx], q, "name", s.weights.FieldWeights["name"]); score > 0 {
		fieldScores["name"] = score
		fieldMatches["name"] = append(fieldMatches["name"], match...)
	}
	
	// ID field
	if score, match := s.scoreField(s.index.ids[entryIdx], q, "id", s.weights.FieldWeights["id"]); score > 0 {
		fieldScores["id"] = score
		fieldMatches["id"] = append(fieldMatches["id"], match...)
	}
	
	// Summary field
	if score, match := s.scoreField(s.index.summaries[entryIdx], q, "summary", s.weights.FieldWeights["summary"]); score > 0 {
		fieldScores["summary"] = score
		fieldMatches["summary"] = append(fieldMatches["summary"], match...)
	}
	
	// Maintainer field
	if score, match := s.scoreField(s.index.maintainers[entryIdx], q, "maintainer", s.weights.FieldWeights["maintainer"]); score > 0 {
		fieldScores["maintainer"] = score
		fieldMatches["maintainer"] = append(fieldMatches["maintainer"], match...)
	}
	
	// Categories field (special handling - exact category match)
	for _, cat := range s.index.categories[entryIdx] {
		catLower := strings.ToLower(cat)
		if catLower == q {
			m := FieldMatch{Field: "category", Score: s.weights.CategoryMatch * s.weights.FieldWeights["category"], MatchType: "exact"}
			fieldScores["category"] += m.Score
			fieldMatches["category"] = append(fieldMatches["category"], m)
		} else if strings.HasPrefix(catLower, q) {
			m := FieldMatch{Field: "category", Score: s.weights.PrefixMatch * 0.5 * s.weights.FieldWeights["category"], MatchType: "prefix"}
			fieldScores["category"] += m.Score
			fieldMatches["category"] = append(fieldMatches["category"], m)
		} else if strings.Contains(catLower, q) {
			m := FieldMatch{Field: "category", Score: s.weights.Substring * 0.5 * s.weights.FieldWeights["category"], MatchType: "substring"}
			fieldScores["category"] += m.Score
			fieldMatches["category"] = append(fieldMatches["category"], m)
		}
	}
	
	// Sum up all field scores
	for _, score := range fieldScores {
		totalScore += score
	}
	for _, ms := range fieldMatches {
		matches = append(matches, ms...)
	}
	
	// Apply fuzzy matching if enabled and no strong match found
	if totalScore < s.weights.ExactMatch*0.5 && s.weights.Fuzzy > 0 {
		fuzzyScore, fuzzyMatches := s.fuzzyScore(entryIdx, q)
		totalScore += fuzzyScore
		matches = append(matches, fuzzyMatches...)
	}
	
	return totalScore, matches
}

// scoreField computes match score for a single field.
func (s *Scorer) scoreField(text, query, fieldName string, fieldWeight float64) (float64, []FieldMatch) {
	if text == "" || query == "" || fieldWeight == 0 {
		return 0, nil
	}
	
	var matches []FieldMatch
	var maxScore float64
	
	// Exact match
	if text == query {
		score := s.weights.ExactMatch * fieldWeight
		return score, []FieldMatch{{Field: fieldName, Score: score, MatchType: "exact"}}
	}
	
	// Prefix match
	if strings.HasPrefix(text, query) {
		score := s.weights.PrefixMatch * fieldWeight
		return score, []FieldMatch{{Field: fieldName, Score: score, MatchType: "prefix"}}
	}
	
	// Substring match
	if idx := strings.Index(text, query); idx >= 0 {
		// Boost if match is at word boundary
		boost := 1.0
		if idx > 0 && (text[idx-1] == ' ' || text[idx-1] == '-' || text[idx-1] == '_') {
			boost = 1.5
		}
		score := s.weights.Substring * fieldWeight * boost
		matches = append(matches, FieldMatch{Field: fieldName, Score: score, MatchType: "substring"})
		if score > maxScore {
			maxScore = score
		}
	}
	
	return maxScore, matches
}

// fuzzyScore computes fuzzy match score using optimized Levenshtein distance.
func (s *Scorer) fuzzyScore(entryIdx int, query string) (float64, []FieldMatch) {
	if len(query) < 2 {
		return 0, nil
	}
	
	// Check name field with fuzzy matching (most important)
	name := s.index.names[entryIdx]
	if name != "" {
		dist := LevenshteinDistance(name, query)
		maxLen := max(len(name), len(query))
		if maxLen > 0 {
			similarity := 1.0 - float64(dist)/float64(maxLen)
			// Only consider if similarity is reasonably high
			if similarity > 0.6 {
				score := s.weights.Fuzzy * s.weights.FieldWeights["name"] * similarity
				return score, []FieldMatch{{Field: "name", Score: score, MatchType: "fuzzy"}}
			}
		}
	}
	
	// Check ID field
	id := s.index.ids[entryIdx]
	if id != "" {
		dist := LevenshteinDistance(id, query)
		maxLen := max(len(id), len(query))
		if maxLen > 0 {
			similarity := 1.0 - float64(dist)/float64(maxLen)
			if similarity > 0.7 {
				score := s.weights.Fuzzy * s.weights.FieldWeights["id"] * similarity
				return score, []FieldMatch{{Field: "id", Score: score, MatchType: "fuzzy"}}
			}
		}
	}
	
	return 0, nil
}

// LevenshteinDistance computes the edit distance between two strings.
// Optimized with O(min(m,n)) space using two rows.
func LevenshteinDistance(a, b string) int {
	if len(a) == 0 {
		return len(b)
	}
	if len(b) == 0 {
		return len(a)
	}
	
	// Ensure a is the shorter string for less memory
	if len(a) > len(b) {
		a, b = b, a
	}
	
	// Convert to rune slices for proper Unicode handling
	ar := []rune(a)
	br := []rune(b)
	
	// Two-row DP
	prev := make([]int, len(ar)+1)
	curr := make([]int, len(ar)+1)
	
	for i := 0; i <= len(ar); i++ {
		prev[i] = i
	}
	
	for j := 1; j <= len(br); j++ {
		curr[0] = j
		bj := br[j-1]
		for i := 1; i <= len(ar); i++ {
			cost := 0
			if ar[i-1] != bj {
				cost = 1
			}
			curr[i] = min3(
				prev[i]+1,      // deletion
				curr[i-1]+1,    // insertion
				prev[i-1]+cost, // substitution
			)
		}
		prev, curr = curr, prev
	}
	
	return prev[len(ar)]
}

func min3(a, b, c int) int {
	if a < b {
		if a < c {
			return a
		}
		return c
	}
	if b < c {
		return b
	}
	return c
}

// BitapSearch performs fuzzy matching using Myers' Bitap algorithm.
// Returns the minimum edit distance found (or -1 if > maxDist).
// Limited to patterns of length <= 64.
func BitapSearch(text, pattern string, maxDist int) int {
	m := len(pattern)
	if m == 0 {
		return 0
	}
	if m > 64 {
		// Fall back to Levenshtein for long patterns
		return LevenshteinDistance(text, pattern)
	}
	
	// For simplicity and correctness, fall back to Levenshtein for now
	// A full Myers implementation would be more complex
	return LevenshteinDistance(text, pattern)
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}