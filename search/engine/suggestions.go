// Package engine provides a high-performance fuzzy search engine for Appman catalog entries.
package engine

import (
	"sort"
	"strings"
)

// SuggestionEngine provides query autocomplete and suggestions.
type SuggestionEngine struct {
	index      *SearchIndex
	expander   *QueryExpander
	maxResults int
}

// NewSuggestionEngine creates a new suggestion engine.
func NewSuggestionEngine(index *SearchIndex, expander *QueryExpander) *SuggestionEngine {
	return &SuggestionEngine{
		index:      index,
		expander:   expander,
		maxResults: 10,
	}
}

// SetMaxResults sets the maximum number of suggestions to return.
func (s *SuggestionEngine) SetMaxResults(n int) {
	if n > 0 {
		s.maxResults = n
	}
}

// Suggest returns autocomplete suggestions for a partial query.
func (s *SuggestionEngine) Suggest(prefix string) []Suggestion {
	if s.index == nil || prefix == "" {
		return nil
	}

	p := strings.ToLower(strings.TrimSpace(prefix))
	if p == "" {
		return nil
	}

	var suggestions []Suggestion
	seen := make(map[string]struct{})

	// 1. Exact name prefixes (highest priority)
	for _, name := range s.index.names {
		if strings.HasPrefix(name, p) {
			if _, ok := seen[name]; !ok {
				suggestions = append(suggestions, Suggestion{
					Text:        name,
					Type:        "name",
					Score:       100 - len(name) + len(p), // shorter completions first
					Description: "App name",
				})
				seen[name] = struct{}{}
			}
		}
	}

	// 2. ID prefixes
	for _, id := range s.index.ids {
		if strings.HasPrefix(id, p) {
			if _, ok := seen[id]; !ok {
				suggestions = append(suggestions, Suggestion{
					Text:        id,
					Type:        "id",
					Score:       90 - len(id) + len(p),
					Description: "App ID",
				})
				seen[id] = struct{}{}
			}
		}
	}

	// 3. Category matches
	for cat := range s.index.categoryBitsets {
		if strings.HasPrefix(cat, p) {
			if _, ok := seen[cat]; !ok {
				suggestions = append(suggestions, Suggestion{
					Text:        cat,
					Type:        "category",
					Score:       80,
					Description: "Category",
				})
				seen[cat] = struct{}{}
			}
		}
	}

	// 4. Maintainer prefixes
	for _, maintainer := range s.index.maintainers {
		if strings.HasPrefix(maintainer, p) {
			if _, ok := seen[maintainer]; !ok {
				suggestions = append(suggestions, Suggestion{
					Text:        maintainer,
					Type:        "maintainer",
					Score:       70 - len(maintainer) + len(p),
					Description: "Maintainer",
				})
				seen[maintainer] = struct{}{}
			}
		}
	}

	// 5. Expanded query suggestions (synonyms/aliases)
	if s.expander != nil {
		expanded := s.expander.Expand(p)
		for _, term := range expanded {
			if term != p {
				if _, ok := seen[term]; !ok {
					suggestions = append(suggestions, Suggestion{
						Text:        term,
						Type:        "expanded",
						Score:       60,
						Description: "Related term",
					})
					seen[term] = struct{}{}
				}
			}
		}
	}

	// 6. Popular trigrams (for fuzzy prefix matching)
	if len(suggestions) < s.maxResults {
		queryTrigrams := GenerateTrigrams(p)
		trigramCounts := make(map[string]int)

		for _, h := range queryTrigrams {
			if postings, ok := s.index.ngramIndex[h]; ok {
				for _, idx := range postings {
					if idx < uint32(len(s.index.names)) {
						name := s.index.names[idx]
						// Find words in name that contain the prefix
						for _, word := range strings.Fields(name) {
							if strings.HasPrefix(word, p) && len(word) > len(p) {
								trigramCounts[word]++
							}
						}
					}
				}
			}
		}

		// Add top trigram-based suggestions
		type termCount struct {
			term  string
			count int
		}
		var terms []termCount
		for t, c := range trigramCounts {
			if _, ok := seen[t]; !ok {
				terms = append(terms, termCount{t, c})
			}
		}
		sort.Slice(terms, func(i, j int) bool {
			return terms[i].count > terms[j].count
		})

		for _, tc := range terms {
			if len(suggestions) >= s.maxResults {
				break
			}
			suggestions = append(suggestions, Suggestion{
				Text:        tc.term,
				Type:        "trigram",
				Score:       50 + tc.count,
				Description: "Suggested completion",
			})
		}
	}

	// Sort by score descending
	sort.Slice(suggestions, func(i, j int) bool {
		return suggestions[i].Score > suggestions[j].Score
	})

	// Limit results
	if len(suggestions) > s.maxResults {
		suggestions = suggestions[:s.maxResults]
	}

	return suggestions
}

// SuggestCategories returns category suggestions for a prefix.
func (s *SuggestionEngine) SuggestCategories(prefix string) []Suggestion {
	if s.index == nil || prefix == "" {
		return nil
	}

	p := strings.ToLower(strings.TrimSpace(prefix))
	var suggestions []Suggestion

	for cat := range s.index.categoryBitsets {
		if strings.HasPrefix(cat, p) {
			count := s.index.categoryBitsets[cat].Count()
			suggestions = append(suggestions, Suggestion{
				Text:        cat,
				Type:        "category",
				Score:       int(count),
				Description: "Category",
			})
		}
	}

	sort.Slice(suggestions, func(i, j int) bool {
		return suggestions[i].Score > suggestions[j].Score
	})

	if len(suggestions) > s.maxResults {
		suggestions = suggestions[:s.maxResults]
	}

	return suggestions
}

// PopularQueries returns the most common search patterns from the index.
func (s *SuggestionEngine) PopularQueries(limit int) []string {
	if s.index == nil || limit <= 0 {
		return nil
	}

	// Extract common terms from names and categories
	termFreq := make(map[string]int)

	for _, name := range s.index.names {
		for _, term := range tokenize(name) {
			if len(term) >= 3 {
				termFreq[term]++
			}
		}
	}

	for cat := range s.index.categoryBitsets {
		termFreq[cat] += 10 // Boost categories
	}

	type termCount struct {
		term  string
		count int
	}
	var terms []termCount
	for t, c := range termFreq {
		terms = append(terms, termCount{t, c})
	}

	sort.Slice(terms, func(i, j int) bool {
		return terms[i].count > terms[j].count
	})

	result := make([]string, 0, limit)
	for _, tc := range terms {
		if len(result) >= limit {
			break
		}
		result = append(result, tc.term)
	}

	return result
}

// SearchSuggestions provides suggestions based on a full query (for "did you mean").
func (s *SuggestionEngine) SearchSuggestions(query string, maxDist int) []Suggestion {
	if s.index == nil || query == "" {
		return nil
	}

	q := strings.ToLower(strings.TrimSpace(query))
	var suggestions []Suggestion
	seen := make(map[string]struct{})

	// Check names with fuzzy matching
	for _, name := range s.index.names {
		// Length-based quick filter: Levenshtein distance >= |len(a) - len(b)|
		if len(name) < len(q)-maxDist || len(name) > len(q)+maxDist {
			continue
		}
		dist := LevenshteinDistance(name, q)
		if dist <= maxDist && dist > 0 {
			if _, ok := seen[name]; !ok {
				suggestions = append(suggestions, Suggestion{
					Text:        name,
					Type:        "correction",
					Score:       100 - dist*10,
					Description: "Did you mean?",
				})
				seen[name] = struct{}{}
			}
		}
	}

	// Check IDs
	for _, id := range s.index.ids {
		if len(id) < len(q)-maxDist || len(id) > len(q)+maxDist {
			continue
		}
		dist := LevenshteinDistance(id, q)
		if dist <= maxDist && dist > 0 {
			if _, ok := seen[id]; !ok {
				suggestions = append(suggestions, Suggestion{
					Text:        id,
					Type:        "correction",
					Score:       90 - dist*10,
					Description: "Did you mean?",
				})
				seen[id] = struct{}{}
			}
		}
	}

	// Check categories
	for cat := range s.index.categoryBitsets {
		if len(cat) < len(q)-maxDist || len(cat) > len(q)+maxDist {
			continue
		}
		dist := LevenshteinDistance(cat, q)
		if dist <= maxDist && dist > 0 {
			if _, ok := seen[cat]; !ok {
				suggestions = append(suggestions, Suggestion{
					Text:        cat,
					Type:        "correction",
					Score:       80 - dist*10,
					Description: "Did you mean?",
				})
				seen[cat] = struct{}{}
			}
		}
	}

	sort.Slice(suggestions, func(i, j int) bool {
		return suggestions[i].Score > suggestions[j].Score
	})

	if len(suggestions) > 5 {
		suggestions = suggestions[:5]
	}

	return suggestions
}