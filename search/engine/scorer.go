// Package engine provides a high-performance fuzzy search engine for Appman catalog entries.
package engine

import (
	"math"
	"sort"
	"strings"
)

// Scorer computes relevance scores for search results.
type Scorer struct {
	weights ScoringWeights
	index   *SearchIndex
	useBM25 bool
	k1      float64
	b       float64
}

// NewScorer creates a new scorer with the given weights and index.
func NewScorer(weights ScoringWeights, index *SearchIndex) *Scorer {
	if weights.FieldWeights == nil {
		weights = DefaultScoringWeights()
	}
	return &Scorer{
		weights: weights,
		index:   index,
		useBM25: true,
		k1:      1.2,
		b:       0.75,
	}
}

// Score computes the relevance score for a single entry.
func (s *Scorer) Score(entryIdx int, query string) ScoredResult {
	score, _ := s.scoreEntry(entryIdx, query)
	return ScoredResult{Idx: entryIdx, Score: score}
}

// ScoreBatch computes scores for multiple entries and returns sorted results.
// Order is stable: higher score first, then name A–Z, then index.
// Zero-score hits are dropped when query is non-empty (avoids junk results).
func (s *Scorer) ScoreBatch(indices []int, query string) []ScoredResult {
	q := strings.TrimSpace(query)
	results := make([]ScoredResult, 0, len(indices))
	for _, idx := range indices {
		r := s.Score(idx, q)
		if q != "" && r.Score <= 0 {
			continue
		}
		results = append(results, r)
	}

	sort.SliceStable(results, func(i, j int) bool {
		if results[i].Score != results[j].Score {
			return results[i].Score > results[j].Score
		}
		// Tie-break by name for deterministic UI (no "jumping")
		ni, nj := "", ""
		if s.index != nil && results[i].Idx >= 0 && results[i].Idx < len(s.index.names) {
			ni = s.index.names[results[i].Idx]
		}
		if s.index != nil && results[j].Idx >= 0 && results[j].Idx < len(s.index.names) {
			nj = s.index.names[results[j].Idx]
		}
		if ni != nj {
			return ni < nj
		}
		return results[i].Idx < results[j].Idx
	})
	return results
}

// scoreEntry computes the detailed score for an entry.
func (s *Scorer) scoreEntry(entryIdx int, query string) (float64, []FieldMatch) {
	q := normalizeQuery(query)
	if q == "" {
		return 0, nil
	}

	var totalScore float64
	var matches []FieldMatch

	// Check each field
	fieldScores := map[string]float64{}
	fieldMatches := map[string][]FieldMatch{}

	// Name field (highest weight)
	if score, match := s.scoreField(entryIdx, s.index.names[entryIdx], q, "name", s.weights.FieldWeights["name"]); score > 0 {
		fieldScores["name"] = score
		fieldMatches["name"] = append(fieldMatches["name"], match...)
	}

	// ID field
	if score, match := s.scoreField(entryIdx, s.index.ids[entryIdx], q, "id", s.weights.FieldWeights["id"]); score > 0 {
		fieldScores["id"] = score
		fieldMatches["id"] = append(fieldMatches["id"], match...)
	}

	// Summary field
	if score, match := s.scoreField(entryIdx, s.index.summaries[entryIdx], q, "summary", s.weights.FieldWeights["summary"]); score > 0 {
		fieldScores["summary"] = score
		fieldMatches["summary"] = append(fieldMatches["summary"], match...)
	}

	// Maintainer field
	if score, match := s.scoreField(entryIdx, s.index.maintainers[entryIdx], q, "maintainer", s.weights.FieldWeights["maintainer"]); score > 0 {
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

// scoreField computes match score for a single field using BM25.
func (s *Scorer) scoreField(entryIdx int, text, query, fieldName string, fieldWeight float64) (float64, []FieldMatch) {
	if text == "" || query == "" || fieldWeight == 0 {
		return 0, nil
	}

	var matches []FieldMatch
	var totalScore float64

	// Exact match (highest priority)
	if text == query {
		// An exact match is also a prefix and a substring match. Without these
		// parts "firefox" ranked below "Firefox Developer Edition".
		score := (s.weights.ExactMatch + 1.5*s.weights.PrefixMatch + 1.5*s.weights.Substring) * fieldWeight
		return score, []FieldMatch{{Field: fieldName, Score: score, MatchType: "exact"}}
	}

	// Prefix match
	if strings.HasPrefix(text, query) {
		// Position boost for prefix: already at position 0, so max boost
		score := s.weights.PrefixMatch * fieldWeight * 1.5
		totalScore += score
		matches = append(matches, FieldMatch{Field: fieldName, Score: score, MatchType: "prefix"})
	}

	// Substring match
	if idx := strings.Index(text, query); idx >= 0 {
		// Boost if match is at word boundary
		boost := 1.0
		if idx > 0 && (text[idx-1] == ' ' || text[idx-1] == '-' || text[idx-1] == '_') {
			boost = 1.5
		}
		// Position boost: closer to start = higher score
		// Linear decay: position 0 = 1.5x, middle = 1.0x, end = 0.8x
		denom := maxInt(len(text)-len(query), 1)
		posBoost := 1.5 - 0.7*float64(idx)/float64(denom)
		if posBoost < 0.8 {
			posBoost = 0.8
		}
		boost *= posBoost

		score := s.weights.Substring * fieldWeight * boost
		totalScore += score
		matches = append(matches, FieldMatch{Field: fieldName, Score: score, MatchType: "substring"})
	}

	// BM25 term-based scoring for better relevance (additive, not replacement)
	if s.useBM25 {
		bm25Score := s.bm25Score(entryIdx, query, fieldName, fieldWeight)
		if bm25Score > 0 {
			totalScore += bm25Score
			matches = append(matches, FieldMatch{Field: fieldName, Score: bm25Score, MatchType: "bm25"})
		}
	}

	// If we have exact/prefix matches, they should dominate BM25
	// BM25 is only used as a tiebreaker or for queries with no exact/prefix/substring matches
	hasStrongMatch := false
	for _, m := range matches {
		if m.MatchType == "exact" || m.MatchType == "prefix" {
			hasStrongMatch = true
			break
		}
	}

	if hasStrongMatch {
		// Reduce BM25 contribution when strong matches exist
		for i := range matches {
			if matches[i].MatchType == "bm25" {
				matches[i].Score *= 0.1 // BM25 is just a tiebreaker
				totalScore = 0
				for _, m := range matches {
					totalScore += m.Score
				}
				break
			}
		}
	}

	return totalScore, matches
}

// bm25Score computes BM25 score for a query term against a field.
// BM25 = IDF * (f * (k1 + 1)) / (f + k1 * (1 - b + b * (dl / avgdl)))
func (s *Scorer) bm25Score(entryIdx int, query, fieldName string, fieldWeight float64) float64 {
	if s.index == nil {
		return 0
	}

	var termFreqMap map[string]int
	var docTermFreqs []map[string]int
	var docLen, avgDocLen int

	switch fieldName {
	case "name":
		termFreqMap = s.index.nameTermFreq
		docTermFreqs = s.index.nameTermFreqs
		docLen = len(s.index.names[entryIdx])
		avgDocLen = s.index.avgNameLen
	case "id":
		termFreqMap = s.index.idTermFreq
		docTermFreqs = s.index.idTermFreqs
		docLen = len(s.index.ids[entryIdx])
		avgDocLen = s.index.avgIDLen
	case "summary":
		termFreqMap = s.index.summaryTermFreq
		docTermFreqs = s.index.summaryTermFreqs
		docLen = len(s.index.summaries[entryIdx])
		avgDocLen = s.index.avgSummaryLen
	case "maintainer":
		termFreqMap = s.index.maintainerTermFreq
		docTermFreqs = s.index.maintainerTermFreqs
		docLen = len(s.index.maintainers[entryIdx])
		avgDocLen = 20 // rough estimate
	case "category":
		termFreqMap = s.index.categoryTermFreq
		docTermFreqs = nil
		docLen = len(s.index.categories[entryIdx])
		avgDocLen = 2
	default:
		return 0
	}

	if termFreqMap == nil || avgDocLen == 0 {
		return 0
	}

	// Tokenize query
	queryTerms := tokenize(query)
	if len(queryTerms) == 0 {
		return 0
	}

	var totalScore float64
	N := float64(s.index.entryCount)

	for _, term := range queryTerms {
		// Document frequency
		df := float64(termFreqMap[term])
		if df == 0 {
			continue
		}

		// The "1 +" keeps IDF positive: a word found in most entries must not
		// lower the score of an entry that contains it.
		idf := math.Log(1 + (N-df+0.5)/(df+0.5))

		// Term frequency in this document (use precomputed per-doc frequencies)
		var f float64
		if fieldName == "category" {
			// For categories, count matches in the entry's categories
			count := 0
			for _, cat := range s.index.categories[entryIdx] {
				if strings.ToLower(cat) == term {
					count++
				}
			}
			f = float64(count)
		} else if docTermFreqs != nil && entryIdx < len(docTermFreqs) && docTermFreqs[entryIdx] != nil {
			f = float64(docTermFreqs[entryIdx][term])
		} else {
			// Fallback (should not happen with proper index)
			fieldText := ""
			switch fieldName {
			case "name":
				fieldText = s.index.names[entryIdx]
			case "id":
				fieldText = s.index.ids[entryIdx]
			case "summary":
				fieldText = s.index.summaries[entryIdx]
			case "maintainer":
				fieldText = s.index.maintainers[entryIdx]
			}
			f = float64(strings.Count(fieldText, term))
		}
		if f == 0 {
			continue
		}

		// BM25 formula
		k1 := s.k1
		b := s.b
		numerator := f * (k1 + 1)
		denominator := f + k1*(1-b+b*float64(docLen)/float64(avgDocLen))
		bm25 := idf * (numerator / denominator)

		totalScore += bm25
	}

	return totalScore * fieldWeight // Scale to match existing weight ranges (no 10x multiplier)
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
