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

	// Expand query with synonyms/aliases for better recall
	expandedQueries := []string{opts.Query}
	if opts.Query != "" && e.queryExpander != nil {
		expandedQueries = e.queryExpander.Expand(opts.Query)
	}

	// Get candidate set - use union of candidates from all expanded queries
	var allCandidates []int
	candidateSet := make(map[int]struct{})

	for _, q := range expandedQueries {
		var candidates []int
		if q != "" {
			candidates = e.index.CandidateSet(q, e.opts.MaxCandidates)
		} else {
			// No query - return all (up to limit)
			candidates = make([]int, e.index.entryCount)
			for i := range candidates {
				candidates[i] = i
			}
		}

		for _, c := range candidates {
			candidateSet[c] = struct{}{}
		}
	}

	allCandidates = make([]int, 0, len(candidateSet))
	for c := range candidateSet {
		allCandidates = append(allCandidates, c)
	}

	// Apply filter if specified
	if opts.Filter != "" {
		filterNode, err := e.filter.Parse(opts.Filter)
		if err != nil {
			return SearchResult{}, err
		}
		allCandidates = e.filter.ApplyCandidates(allCandidates, filterNode)
	}

	// Score candidates using the ORIGINAL query (not expanded) for scoring relevance
	scored := e.scorer.ScoreBatch(allCandidates, opts.Query)

	// When user typed a query: only keep apps that actually match textually.
	// This makes the list shrink instead of merely re-ordering the whole catalog.
	if q := strings.TrimSpace(opts.Query); q != "" {
		scored = filterTextualMatches(e.index, scored, q)
	}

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

	// Hits before limit (for "found X of Y")
	totalHits := len(scored)

	// Apply limit
	limit := opts.Limit
	if limit <= 0 {
		limit = 20
	}

	// Apply MMR diversification for better result variety (if enabled)
	if opts.Diversify && len(scored) > limit {
		scored = applyMMR(scored, e.index, limit, 0.7)
	} else if len(scored) > limit {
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

	searchTime := time.Since(start)
	fromCache := e.cache != nil && e.cache.mode == CacheModeFile

	// Record analytics
	if e.analytics != nil {
		e.analytics.RecordQuery(opts.Query, len(entries), searchTime, fromCache)
		if opts.Filter != "" {
			e.analytics.RecordFilterUsage(opts.Filter)
		}
	}

	catalogTotal := 0
	if e.index != nil {
		catalogTotal = e.index.entryCount
	}
	return SearchResult{
		Entries:      entries,
		TotalHits:    totalHits,
		CatalogTotal: catalogTotal,
		SearchTime:   searchTime,
		FromCache:    fromCache,
	}, nil
}


// filterTextualMatches keeps only entries where the query appears in
// name, id, summary, maintainer, or category (case-insensitive).
func filterTextualMatches(idx *SearchIndex, scored []ScoredResult, query string) []ScoredResult {
	if idx == nil || query == "" {
		return scored
	}
	q := normalizeQuery(query)
	out := make([]ScoredResult, 0, len(scored))
	for _, r := range scored {
		if r.Idx < 0 || r.Idx >= idx.entryCount {
			continue
		}
		if entryMatchesQuery(idx, r.Idx, q) {
			out = append(out, r)
		}
	}
	return out
}

func entryMatchesQuery(idx *SearchIndex, i int, q string) bool {
	if strings.Contains(idx.names[i], q) || strings.Contains(idx.ids[i], q) {
		return true
	}
	if strings.Contains(idx.summaries[i], q) || strings.Contains(idx.maintainers[i], q) {
		return true
	}
	for _, cat := range idx.categories[i] {
		if strings.Contains(strings.ToLower(cat), q) {
			return true
		}
	}
	return false
}

// applyMMR applies Maximal Marginal Relevance to diversify results.
// lambda controls the trade-off between relevance (1.0) and diversity (0.0).
func applyMMR(scored []ScoredResult, index *SearchIndex, limit int, lambda float64) []ScoredResult {
	if len(scored) <= limit || lambda >= 1.0 {
		if len(scored) > limit {
			return scored[:limit]
		}
		return scored
	}

	selected := make([]ScoredResult, 0, limit)
	remaining := make([]ScoredResult, len(scored))
	copy(remaining, scored)

	// Select first result (highest score)
	selected = append(selected, remaining[0])
	remaining = remaining[1:]

	// Iteratively select results that maximize MMR score
	for len(selected) < limit && len(remaining) > 0 {
		bestIdx := -1
		bestMMR := -1.0

		for i, candidate := range remaining {
			// Compute similarity to already selected results
			maxSim := 0.0
			for _, sel := range selected {
				sim := computeSimilarity(index, candidate.Idx, sel.Idx)
				if sim > maxSim {
					maxSim = sim
				}
			}

			// MMR = lambda * relevance - (1 - lambda) * max_similarity
			// Normalize relevance to 0-1 range (assuming max score ~1000)
			relevance := candidate.Score / 1000.0
			if relevance > 1.0 {
				relevance = 1.0
			}
			mmr := lambda*relevance - (1.0-lambda)*maxSim

			if mmr > bestMMR {
				bestMMR = mmr
				bestIdx = i
			}
		}

		if bestIdx >= 0 {
			selected = append(selected, remaining[bestIdx])
			// Remove selected from remaining
			remaining = append(remaining[:bestIdx], remaining[bestIdx+1:]...)
		} else {
			break
		}
	}

	return selected
}

// computeSimilarity computes Jaccard similarity between two entries based on categories and terms.
func computeSimilarity(index *SearchIndex, idx1, idx2 int) float64 {
	if index == nil || idx1 < 0 || idx2 < 0 || idx1 >= index.entryCount || idx2 >= index.entryCount {
		return 0
	}

	// Category overlap (primary signal) - sorted slice intersection avoids map allocations
	rawCats1 := index.categories[idx1]
	rawCats2 := index.categories[idx2]

	cats1 := make([]string, len(rawCats1))
	for i, c := range rawCats1 {
		cats1[i] = strings.ToLower(c)
	}
	cats2 := make([]string, len(rawCats2))
	for i, c := range rawCats2 {
		cats2[i] = strings.ToLower(c)
	}
	sort.Strings(cats1)
	sort.Strings(cats2)

	intersection := 0
	i, j := 0, 0
	for i < len(cats1) && j < len(cats2) {
		cmp := strings.Compare(cats1[i], cats2[j])
		if cmp == 0 {
			intersection++
			i++
			j++
		} else if cmp < 0 {
			i++
		} else {
			j++
		}
	}

	if len(cats1) == 0 && len(cats2) == 0 {
		return 0
	}

	union := len(cats1) + len(cats2) - intersection
	catSim := float64(intersection) / float64(union)

	nameSim := stringSimilarity(index.names[idx1], index.names[idx2])

	return 0.7*catSim + 0.3*nameSim
}

// stringSimilarity computes a simple string similarity (Jaro-Winkler approximation).
func stringSimilarity(a, b string) float64 {
	if a == b {
		return 1.0
	}
	if len(a) == 0 || len(b) == 0 {
		return 0.0
	}

	// Simple Jaccard on character trigrams
	trigramsA := getTrigrams(a)
	trigramsB := getTrigrams(b)

	intersection := 0
	i, j := 0, 0
	for i < len(trigramsA) && j < len(trigramsB) {
		cmp := strings.Compare(trigramsA[i], trigramsB[j])
		if cmp == 0 {
			intersection++
			i++
			j++
		} else if cmp < 0 {
			i++
		} else {
			j++
		}
	}

	union := len(trigramsA) + len(trigramsB) - intersection
	if union == 0 {
		return 0
	}

	return float64(intersection) / float64(union)
}

func getTrigrams(s string) []string {
	runes := []rune(s)
	n := len(runes)
	if n < 3 {
		return nil
	}
	trigrams := make([]string, 0, n-2)
	for i := 0; i <= n-3; i++ {
		trigrams = append(trigrams, string(runes[i:i+3]))
	}
	sort.Strings(trigrams)
	return trigrams
}

// RecordClick records a user click on a search result for analytics.
func (e *SearchEngine) RecordClick(position int) {
	if e.analytics != nil {
		e.analytics.RecordClick(position)
	}
}

// RecordSuggestionClick records a user click on a suggestion for analytics.
func (e *SearchEngine) RecordSuggestionClick() {
	if e.analytics != nil {
		e.analytics.RecordSuggestionClick()
	}
}

// GetAnalytics returns the search analytics.
func (e *SearchEngine) GetAnalytics() *SearchAnalytics {
	return e.analytics
}

// SearchStreaming performs a search and streams results via a channel.
// Useful for interactive UIs that want to show results incrementally.
// The caller should call the Cancel function to terminate the search early.
func (e *SearchEngine) SearchStreaming(opts SearchOptions) StreamingResult {
	ctx := opts.Context
	if ctx == nil {
		ctx = context.Background()
	}
	ctx, cancel := context.WithCancel(ctx)
	ch := make(chan ScoredEntry, 32)

	go func() {
		defer close(ch)
		defer cancel()

		// Expand query with synonyms/aliases for better recall
		expandedQueries := []string{opts.Query}
		if opts.Query != "" && e.queryExpander != nil {
			expandedQueries = e.queryExpander.Expand(opts.Query)
		}

		// Get candidate set - use union of candidates from all expanded queries
		var allCandidates []int
		candidateSet := make(map[int]struct{})

		for _, q := range expandedQueries {
			var candidates []int
			if q != "" {
				candidates = e.index.CandidateSet(q, e.opts.MaxCandidates)
			} else {
				candidates = make([]int, e.index.entryCount)
				for i := range candidates {
					candidates[i] = i
				}
			}

			for _, c := range candidates {
				candidateSet[c] = struct{}{}
			}
		}

		allCandidates = make([]int, 0, len(candidateSet))
		for c := range candidateSet {
			allCandidates = append(allCandidates, c)
		}

		if opts.Filter != "" {
			filterNode, err := e.filter.Parse(opts.Filter)
			if err != nil {
				return
			}
			allCandidates = e.filter.ApplyCandidates(allCandidates, filterNode)
		}

		limit := opts.Limit
		if limit <= 0 {
			limit = 20
		}

		// Score all candidates first
		scored := e.scorer.ScoreBatch(allCandidates, opts.Query)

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
			case <-ctx.Done():
				return
			}
		}
	}()

	return StreamingResult{Results: ch, Cancel: cancel}
}

// BuildIndex builds the search index from AppmanIndex entries.
func (e *SearchEngine) BuildIndex(entries []types.AppmanIndex) error {
	if len(entries) == 0 {
		return nil
	}

	idx := &SearchIndex{
		entries:            make([]types.AppmanIndex, len(entries)),
		names:              make([]string, len(entries)),
		ids:                make([]string, len(entries)),
		summaries:          make([]string, len(entries)),
		maintainers:        make([]string, len(entries)),
		categories:         make([][]string, len(entries)),
		images:             make([]string, len(entries)),
		links:              make([][]types.AppmanSource, len(entries)),
		idToIdx:            make(map[string]int),
		nameTermFreq:       make(map[string]int),
		idTermFreq:         make(map[string]int),
		summaryTermFreq:    make(map[string]int),
		maintainerTermFreq: make(map[string]int),
		categoryTermFreq:   make(map[string]int),
		nameTermFreqs:      make([]map[string]int, len(entries)),
		idTermFreqs:        make([]map[string]int, len(entries)),
		summaryTermFreqs:   make([]map[string]int, len(entries)),
		maintainerTermFreqs: make([]map[string]int, len(entries)),
		version:            e.opts.IndexVersion,
		builtAt:            time.Now(),
	}

	// Copy and preprocess entries
	categorySet := make(map[string]struct{})
	totalNameLen := 0
	totalIDLen := 0
	totalSummaryLen := 0

	// First pass: collect term frequencies per field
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
		totalIDLen += len(idLower)
		totalSummaryLen += len(summaryLower)

		// Build per-document term frequencies
		idx.nameTermFreqs[i] = make(map[string]int)
		for _, term := range tokenize(nameLower) {
			idx.nameTermFreq[term]++
			idx.nameTermFreqs[i][term]++
		}
		idx.idTermFreqs[i] = make(map[string]int)
		for _, term := range tokenize(idLower) {
			idx.idTermFreq[term]++
			idx.idTermFreqs[i][term]++
		}
		idx.summaryTermFreqs[i] = make(map[string]int)
		for _, term := range tokenize(summaryLower) {
			idx.summaryTermFreq[term]++
			idx.summaryTermFreqs[i][term]++
		}
		idx.maintainerTermFreqs[i] = make(map[string]int)
		for _, term := range tokenize(maintainerLower) {
			idx.maintainerTermFreq[term]++
			idx.maintainerTermFreqs[i][term]++
		}

		// Collect unique categories
		for _, cat := range entry.Categories {
			catLower := strings.ToLower(cat)
			categorySet[catLower] = struct{}{}
			idx.categoryTermFreq[catLower]++
		}
	}

	idx.entryCount = len(entries)
	if idx.entryCount > 0 {
		idx.avgNameLen = totalNameLen / idx.entryCount
		idx.avgIDLen = totalIDLen / idx.entryCount
		idx.avgSummaryLen = totalSummaryLen / idx.entryCount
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

	// Build category hierarchy
	idx.categoryTree, idx.categoryParents = buildCategoryHierarchy(categorySet)

	e.index = idx
	var weights ScoringWeights
	if e.opts.ScoringWeights != nil {
		weights = *e.opts.ScoringWeights
	}
	e.scorer = NewScorer(weights, idx)
	e.filter = NewFilterEngine(idx)
	e.suggester = NewSuggestionEngine(idx, e.queryExpander)

	// Save to cache if enabled
	if e.cache != nil {
		if err := e.cache.Save(idx); err != nil {
			// Cache save failure is non-fatal
		}
	}

	return nil
}

// buildCategoryHierarchy builds a parent-child relationship map for categories.
// Uses common prefixes and known category groupings.
func buildCategoryHierarchy(categories map[string]struct{}) (map[string][]string, map[string]string) {
	tree := make(map[string][]string)
	parents := make(map[string]string)

	// Known category hierarchy for tech/apps
	hierarchy := map[string][]string{
		"development":   {"editor", "ide", "terminal", "shell", "cli", "debugger", "profiler", "build", "vcs", "git", "github", "gitlab", "ci", "cd", "testing", "linter", "formatter"},
		"network":       {"vpn", "proxy", "firewall", "dns", "ssh", "remote", "download", "transfer", "sync", "sharing", "web", "browser", "api", "http", "grpc"},
		"database":      {"sql", "nosql", "cache", "kv", "key-value", "postgres", "mysql", "redis", "mongodb", "sqlite", "migration", "orm"},
		"container":     {"docker", "kubernetes", "k8s", "podman", "helm", "orchestration", "registry", "image", "runtime"},
		"cloud":         {"aws", "gcp", "azure", "serverless", "faas", "iaas", "paas", "infrastructure", "terraform", "pulumi", "ansible"},
		"monitoring":    {"observability", "metrics", "logging", "tracing", "alerting", "prometheus", "grafana", "loki", "jaeger", "zipkin"},
		"security":      {"vulnerability", "scan", "audit", "compliance", "encryption", "secrets", "vault", "auth", "oauth", "sso"},
		"utility":       {"file", "archive", "compression", "backup", "sync", "rename", "search", "find", "diff", "patch", "convert", "format"},
		"editor":        {"code", "text", "markdown", "notes", "wiki", "documentation", "writing", "publishing"},
		"terminal":      {"shell", "console", "cli", "multiplexer", "tmux", "screen", "prompt", "completion"},
		"multimedia":    {"image", "video", "audio", "editor", "viewer", "player", "converter", "streaming", "recording"},
		"communication": {"chat", "email", "video", "conferencing", "messaging", "irc", "matrix", "slack", "discord", "telegram"},
		"productivity":  {"notes", "todo", "calendar", "timer", "pomodoro", "focus", "time", "tracking", "project", "task"},
		"system":        {"monitor", "process", "memory", "disk", "cpu", "network", "service", "daemon", "init", "log", "journal"},
		"virtualization": {"vm", "hypervisor", "qemu", "virtualbox", "vmware", "libvirt", "kvm", "xen"},
	}

	// Build tree from known hierarchy
	for parent, children := range hierarchy {
		for _, child := range children {
			if _, ok := categories[child]; ok {
				tree[parent] = append(tree[parent], child)
				parents[child] = parent
			}
		}
	}

	// Add uncategorized categories as root level
	for cat := range categories {
		if _, hasParent := parents[cat]; !hasParent {
			if _, ok := hierarchy[cat]; ok {
				// This is a known parent category
				continue // already processed
			}
			// Unknown category - treat as root
			tree["other"] = append(tree["other"], cat)
			parents[cat] = "other"
		}
	}

	return tree, parents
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

// Suggest returns autocomplete suggestions for a partial query.
func (e *SearchEngine) Suggest(prefix string) []Suggestion {
	if e.suggester == nil {
		return nil
	}
	if e.analytics != nil {
		e.analytics.RecordSuggestionRequest()
	}
	return e.suggester.Suggest(prefix)
}

// SuggestCategories returns category suggestions for a prefix.
func (e *SearchEngine) SuggestCategories(prefix string) []Suggestion {
	if e.suggester == nil {
		return nil
	}
	return e.suggester.SuggestCategories(prefix)
}

// PopularQueries returns popular search terms from the index.
func (e *SearchEngine) PopularQueries(limit int) []string {
	if e.suggester == nil {
		return nil
	}
	return e.suggester.PopularQueries(limit)
}

// SearchSuggestions returns "did you mean" corrections for a query.
func (e *SearchEngine) SearchSuggestions(query string, maxDist int) []Suggestion {
	if e.suggester == nil {
		return nil
	}
	return e.suggester.SearchSuggestions(query, maxDist)
}