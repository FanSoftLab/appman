// Package engine provides a high-performance fuzzy search engine for Appman catalog entries.
package engine

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"appman/types"
)

// Search performs a search query and returns results.
func (e *SearchEngine) Search(opts SearchOptions) (SearchResult, error) {
	start := time.Now()

	// Get candidate set
	var candidates []int
	if opts.Query != "" {
		candidates = e.index.CandidateSet(opts.Query, e.opts.MaxCandidates)
	} else {
		// No query - return all (up to limit)
		candidates = make([]int, e.index.entryCount)
		for i := range candidates {
			candidates[i] = i
		}
	}

	// Apply filter if specified
	if opts.Filter != "" {
		filterNode, err := e.filter.Parse(opts.Filter)
		if err != nil {
			return SearchResult{}, err
		}
		candidates = e.filter.ApplyCandidates(candidates, filterNode)
	}

	// Score candidates
	scored := e.scorer.ScoreBatch(candidates, opts.Query)

	// Apply minimum score threshold
	if opts.MinScore > 0 {
		filtered := make([]ScoredResult, 0, len(scored))
		for _, r := range scored {
			if r.Score >= opts.MinScore {
				filtered = append(filtered, r)
			}
		}
		scored = filtered
	}

	// Apply limit
	limit := opts.Limit
	if limit <= 0 {
		limit = 20
	}
	if len(scored) > limit {
		scored = scored[:limit]
	}

	// Convert to ScoredEntry with full entry data
	entries := make([]ScoredEntry, len(scored))
	for i, r := range scored {
		// Re-score to get field matches
		_, matches := e.scorer.scoreEntry(r.Idx, opts.Query)
		entries[i] = ScoredEntry{
			Entry:   &e.index.entries[r.Idx],
			Score:   r.Score,
			Matches: matches,
		}
	}

	return SearchResult{
		Entries:    entries,
		TotalHits:  len(scored),
		SearchTime: time.Since(start),
		FromCache:  e.cache != nil && e.cache.mode == CacheModeFile,
	}, nil
}

// SearchStreaming performs a search and streams results via a channel.
// Useful for interactive UIs that want to show results incrementally.
func (e *SearchEngine) SearchStreaming(opts SearchOptions) <-chan ScoredEntry {
	ch := make(chan ScoredEntry, 32)

	go func() {
		defer close(ch)

		var candidates []int
		if opts.Query != "" {
			candidates = e.index.CandidateSet(opts.Query, e.opts.MaxCandidates)
		} else {
			candidates = make([]int, e.index.entryCount)
			for i := range candidates {
				candidates[i] = i
			}
		}

		if opts.Filter != "" {
			filterNode, err := e.filter.Parse(opts.Filter)
			if err != nil {
				return
			}
			candidates = e.filter.ApplyCandidates(candidates, filterNode)
		}

		limit := opts.Limit
		if limit <= 0 {
			limit = 20
		}

		// Score all candidates first
		scored := e.scorer.ScoreBatch(candidates, opts.Query)

		// Apply min score
		if opts.MinScore > 0 {
			filtered := make([]ScoredResult, 0, len(scored))
			for _, r := range scored {
				if r.Score >= opts.MinScore {
					filtered = append(filtered, r)
				}
			}
			scored = filtered
		}

		// Sort by score descending
		sort.Slice(scored, func(i, j int) bool {
			return scored[i].Score > scored[j].Score
		})

		// Send top results
		for i, r := range scored {
			if i >= limit {
				break
			}
			_, matches := e.scorer.scoreEntry(r.Idx, opts.Query)
			select {
			case ch <- ScoredEntry{
				Entry:   &e.index.entries[r.Idx],
				Score:   r.Score,
				Matches: matches,
			}:
			case <-context.Background().Done():
				return
			}
		}
	}()

	return ch
}

// BuildIndex builds the search index from AppmanIndex entries.
func (e *SearchEngine) BuildIndex(entries []types.AppmanIndex) error {
	if len(entries) == 0 {
		return nil
	}

	idx := &SearchIndex{
		entries:     make([]types.AppmanIndex, len(entries)),
		names:       make([]string, len(entries)),
		ids:         make([]string, len(entries)),
		summaries:   make([]string, len(entries)),
		maintainers: make([]string, len(entries)),
		categories:  make([][]string, len(entries)),
		images:      make([]string, len(entries)),
		links:       make([][]types.AppmanSource, len(entries)),
		idToIdx:     make(map[string]int),
		version:     e.opts.IndexVersion,
		builtAt:     time.Now(),
	}

	// Copy and preprocess entries
	categorySet := make(map[string]struct{})
	totalNameLen := 0

	for i, entry := range entries {
		idx.entries[i] = entry

		// Pre-lowercase for fast comparison
		nameLower := strings.ToLower(entry.Name)
		idLower := strings.ToLower(entry.ID)
		summaryLower := strings.ToLower(entry.Summary)
		maintainerLower := strings.ToLower(entry.Maintainer)

		idx.names[i] = nameLower
		idx.ids[i] = idLower
		idx.summaries[i] = summaryLower
		idx.maintainers[i] = maintainerLower
		idx.categories[i] = entry.Categories
		idx.images[i] = entry.Image
		idx.links[i] = entry.Links

		idx.idToIdx[entry.ID] = i
		totalNameLen += len(nameLower)

		// Collect unique categories
		for _, cat := range entry.Categories {
			categorySet[strings.ToLower(cat)] = struct{}{}
		}
	}

	idx.entryCount = len(entries)
	if idx.entryCount > 0 {
		idx.avgNameLen = totalNameLen / idx.entryCount
	}

	// Build n-gram index
	idx.ngramIndex = BuildNgramIndex(entries)

	// Build category bitsets
	idx.categoryBitsets = make(map[string]*BitSet)
	for cat := range categorySet {
		bs := NewBitSet(uint(idx.entryCount))
		for i, entry := range entries {
			for _, c := range entry.Categories {
				if strings.ToLower(c) == cat {
					bs.Set(uint(i))
					break
				}
			}
		}
		idx.categoryBitsets[cat] = bs
	}

	e.index = idx
	var weights ScoringWeights
	if e.opts.ScoringWeights != nil {
		weights = *e.opts.ScoringWeights
	}
	e.scorer = NewScorer(weights, idx)
	e.filter = NewFilterEngine(idx)

	// Save to cache if enabled
	if e.cache != nil {
		if err := e.cache.Save(idx); err != nil {
			// Cache save failure is non-fatal
		}
	}

	return nil
}

// GetEntry returns an entry by index.
func (e *SearchEngine) GetEntry(idx int) *types.AppmanIndex {
	if e.index == nil || idx < 0 || idx >= e.index.entryCount {
		return nil
	}
	return &e.index.entries[idx]
}

// GetEntryByID returns an entry by ID.
func (e *SearchEngine) GetEntryByID(id string) *types.AppmanIndex {
	if e.index == nil {
		return nil
	}
	if idx, ok := e.index.idToIdx[id]; ok {
		return &e.index.entries[idx]
	}
	return nil
}

// GetAllEntries returns all entries (for non-search listing).
func (e *SearchEngine) GetAllEntries() []types.AppmanIndex {
	if e.index == nil {
		return nil
	}
	return e.index.entries
}

// FormatPreview builds a preview string for an entry (compatible with existing UI).
func (e *SearchEngine) FormatPreview(entryIdx, width, height int) string {
	if e.index == nil || entryIdx < 0 || entryIdx >= e.index.entryCount {
		return ""
	}
	entry := e.index.entries[entryIdx]
	return formatPreviewEntry(entry, width, height)
}

// formatPreviewEntry builds the side panel from catalog data only (no network).
// Order: identity → description → sources → keys.
func formatPreviewEntry(app types.AppmanIndex, width, height int) string {
	col := width - 4
	if col < 28 {
		col = 32
	}
	if col > 56 {
		col = 56
	}

	var b strings.Builder
	label := func(k, v string) {
		if v == "" {
			return
		}
		b.WriteString(fmt.Sprintf("%-11s %s\n", k, trunc(v, col-12)))
	}

	// 1. Title
	b.WriteString(app.Name)
	b.WriteString("\n")
	b.WriteString(strings.Repeat("─", min(col, 44)))
	b.WriteString("\n\n")

	// 2. Identity
	if app.Maintainer != "" {
		label("Maintainer", app.Maintainer)
	}
	if len(app.Categories) > 0 {
		label("Category", strings.Join(app.Categories, ", "))
	}

	// 3. Description
	summary := stripTags(app.Summary)
	if summary != "" && !strings.EqualFold(strings.TrimSpace(summary), strings.TrimSpace(app.Name)) {
		b.WriteString("\n")
		for _, line := range splitByWidth(summary, col) {
			b.WriteString(line)
			b.WriteString("\n")
		}
	}

	// 4. Sources (sorted by type for stable reading)
	if len(app.Links) > 0 {
		b.WriteString("\n")
		links := append([]types.AppmanSource(nil), app.Links...)
		sort.SliceStable(links, func(i, j int) bool {
			return linkRank(links[i].Type) < linkRank(links[j].Type)
		})
		for _, l := range links {
			typ := l.Type
			if typ == "" {
				typ = "Link"
			}
			label(typ, l.URL)
		}
	}

	// 5. Keys
	b.WriteString("\n")
	b.WriteString("Enter · details (version, size)\n")
	b.WriteString("Esc   · cancel")
	return b.String()
}

// linkRank orders common link types for display.
func linkRank(t string) int {
	switch strings.ToLower(strings.TrimSpace(t)) {
	case "github":
		return 0
	case "download":
		return 1
	case "website", "home", "homepage":
		return 2
	default:
		return 10
	}
}


// Helper functions (duplicated from cli.go for standalone engine use)
func stripTags(s string) string {
	var b strings.Builder
	inTag := false
	for _, r := range s {
		switch {
		case r == '<':
			inTag = true
		case r == '>':
			inTag = false
		case !inTag:
			b.WriteRune(r)
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

func splitByWidth(str string, size int) []string {
	if size < 8 {
		size = 40
	}
	runes := []rune(str)
	var out []string
	for i := 0; i < len(runes); i += size {
		end := i + size
		if end > len(runes) {
			end = len(runes)
		}
		out = append(out, string(runes[i:end]))
	}
	return out
}

func trunc(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	if max <= 1 {
		return string(r[:max])
	}
	return string(r[:max-1]) + "…"
}