// Package engine provides a high-performance fuzzy search engine for Appman catalog entries.
package engine

import (
	"strings"
	"unicode"

	"appman/types"
)

// FNV-1a 32-bit constants
const (
	fnvOffset32 uint32 = 2166136261
	fnvPrime32  uint32 = 16777619
)

// GenerateTrigrams returns FNV-1a hashes of all trigrams with boundary markers.
// Input is normalized to NFC and lowercased.
func GenerateTrigrams(s string) []uint32 {
	// Normalize to NFC and lowercase (Latin + Cyrillic + …)
	s = normalizeQuery(s)
	
	// Pad with boundaries: ^ at start, $ at end
	// e.g., "firefox" -> "^fi", "fir", "ire", "ref", "efo", "fox", "ox$"
	runes := []rune(s)
	if len(runes) == 0 {
		return nil
	}
	
	// Pre-allocate: len(runes) + 2 for boundaries, minus 2 for trigram size = len+1 trigrams max
	// Actually: with boundaries we have len+2 runes, producing len trigrams
	maxTrigrams := len(runes) + 1
	if maxTrigrams < 1 {
		maxTrigrams = 1
	}
	trigrams := make([]uint32, 0, maxTrigrams)
	
	// Add start boundary
	prev2 := '^'
	prev1 := '^'
	
	for _, r := range runes {
		// Only process printable characters, skip control chars
		if unicode.IsControl(r) {
			continue
		}
		var h uint32 = fnvOffset32
		h = (h ^ uint32(prev2)) * fnvPrime32
		h = (h ^ uint32(prev1)) * fnvPrime32
		h = (h ^ uint32(r)) * fnvPrime32
		trigrams = append(trigrams, h)
		prev2 = prev1
		prev1 = r
	}
	
	// Add end boundary
	var h uint32 = fnvOffset32
	h = (h ^ uint32(prev2)) * fnvPrime32
	h = (h ^ uint32(prev1)) * fnvPrime32
	h = (h ^ uint32('$')) * fnvPrime32
	trigrams = append(trigrams, h)
	
	return trigrams
}

// BuildNgramIndex creates an inverted index mapping trigram hashes to sorted entry indices.
func BuildNgramIndex(entries []types.AppmanIndex) map[uint32][]uint32 {
	index := make(map[uint32]map[int]struct{})
	
	for i, entry := range entries {
		// Collect all trigrams from all searchable fields
		allTrigrams := make(map[uint32]struct{})
		
		// Name (highest weight)
		for _, h := range GenerateTrigrams(entry.Name) {
			allTrigrams[h] = struct{}{}
		}
		// ID
		for _, h := range GenerateTrigrams(entry.ID) {
			allTrigrams[h] = struct{}{}
		}
		// Summary
		for _, h := range GenerateTrigrams(entry.Summary) {
			allTrigrams[h] = struct{}{}
		}
		// Maintainer
		for _, h := range GenerateTrigrams(entry.Maintainer) {
			allTrigrams[h] = struct{}{}
		}
		// Categories
		for _, cat := range entry.Categories {
			for _, h := range GenerateTrigrams(cat) {
				allTrigrams[h] = struct{}{}
			}
		}
		
		// Add entry index to each trigram's posting list
		for h := range allTrigrams {
			if index[h] == nil {
				index[h] = make(map[int]struct{})
			}
			index[h][i] = struct{}{}
		}
	}
	
	// Convert to sorted slices for efficient intersection
	result := make(map[uint32][]uint32, len(index))
	for h, entriesMap := range index {
		postings := make([]uint32, 0, len(entriesMap))
		for idx := range entriesMap {
			postings = append(postings, uint32(idx))
		}
		// Sort for efficient merging
		quickSortUint32(postings)
		result[h] = postings
	}
	
	return result
}

// quickSortUint32 sorts a slice of uint32 in place.
func quickSortUint32(a []uint32) {
	if len(a) < 2 {
		return
	}
	pivot := a[len(a)/2]
	i, j := 0, len(a)-1
	for i <= j {
		for a[i] < pivot {
			i++
		}
		for a[j] > pivot {
			j--
		}
		if i <= j {
			a[i], a[j] = a[j], a[i]
			i++
			j--
		}
	}
	quickSortUint32(a[:j+1])
	quickSortUint32(a[i:])
}

// CandidateSet returns candidate entry indices for a query string.
// It uses trigram intersection to find entries sharing trigrams with the query.
func (idx *SearchIndex) CandidateSet(query string, maxCandidates int) []int {
	if maxCandidates <= 0 {
		maxCandidates = idx.entryCount
	}
	
	queryTrigrams := GenerateTrigrams(query)
	if len(queryTrigrams) == 0 {
		return nil
	}
	
	// Count trigram frequencies to find rarest trigrams first
	type trigramFreq struct {
		hash  uint32
		count int
	}
	freqs := make([]trigramFreq, 0, len(queryTrigrams))
	for _, h := range queryTrigrams {
		if postings, ok := idx.ngramIndex[h]; ok {
			freqs = append(freqs, trigramFreq{h, len(postings)})
		}
	}
	
	if len(freqs) == 0 {
		return nil
	}
	
	// Sort by frequency (rarest first) for efficient intersection
	for i := 0; i < len(freqs)-1; i++ {
		for j := i + 1; j < len(freqs); j++ {
			if freqs[i].count > freqs[j].count {
				freqs[i], freqs[j] = freqs[j], freqs[i]
			}
		}
	}
	
	// Start with the rarest trigram's postings
	candidates := make([]uint32, freqs[0].count)
	copy(candidates, idx.ngramIndex[freqs[0].hash])
	
	// Intersect with remaining trigrams (early exit if too few candidates)
	for i := 1; i < len(freqs) && len(candidates) > maxCandidates; i++ {
		candidates = intersectSorted(candidates, idx.ngramIndex[freqs[i].hash])
	}
	
	// If intersection is too small (or empty), fall back to union of all trigrams
	// This handles short queries, typos, and partial matches
	if len(candidates) < maxCandidates/4 {
		// Union of all matching trigrams
		unionSet := make(map[uint32]struct{})
		for _, tf := range freqs {
			if postings, ok := idx.ngramIndex[tf.hash]; ok {
				for _, c := range postings {
					unionSet[c] = struct{}{}
				}
			}
		}
		candidates = make([]uint32, 0, len(unionSet))
		for c := range unionSet {
			candidates = append(candidates, c)
		}
	}
	
	// Always include direct name/id substring matches (trigrams can miss short / odd tokens)
	q := normalizeQuery(strings.TrimSpace(query))
	seen := make(map[uint32]struct{}, len(candidates))
	for _, c := range candidates {
		seen[c] = struct{}{}
	}
	if q != "" && idx.names != nil {
		for i, name := range idx.names {
			if strings.Contains(name, q) || (i < len(idx.ids) && strings.Contains(idx.ids[i], q)) {
				u := uint32(i)
				if _, ok := seen[u]; !ok {
					candidates = append(candidates, u)
					seen[u] = struct{}{}
				}
			}
		}
	}

	// Convert to []int and limit
	result := make([]int, 0, min(len(candidates), maxCandidates))
	for _, c := range candidates {
		result = append(result, int(c))
		if len(result) >= maxCandidates {
			break
		}
	}

	return result
}

// intersectSorted returns the intersection of two sorted uint32 slices.
func intersectSorted(a, b []uint32) []uint32 {
	if len(a) == 0 || len(b) == 0 {
		return nil
	}
	result := make([]uint32, 0, minUint32(uint32(len(a)), uint32(len(b))))
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		if a[i] == b[j] {
			result = append(result, a[i])
			i++
			j++
		} else if a[i] < b[j] {
			i++
		} else {
			j++
		}
	}
	return result
}