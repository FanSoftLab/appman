// Package engine provides benchmarks for the search engine.
package engine

import (
	"testing"
	"time"

	"appman/types"
)

// BenchmarkGenerateTrigrams benchmarks trigram generation.
func BenchmarkGenerateTrigrams(b *testing.B) {
	queries := []string{"fire", "fox", "editor", "code", "terminal", "docker", "kubernetes"}
	b.ResetTimer()
	for b.Loop() {
		for _, q := range queries {
			GenerateTrigrams(q)
		}
	}
}

// BenchmarkBuildNgramIndex benchmarks index building.
func BenchmarkBuildNgramIndex(b *testing.B) {
	apps := generateTestApps(5000)
	b.ResetTimer()
	for b.Loop() {
		BuildNgramIndex(apps)
	}
}

// BenchmarkCandidateSet benchmarks candidate set generation.
func BenchmarkCandidateSet(b *testing.B) {
	apps := generateTestApps(5000)
	idx := &SearchIndex{
		ngramIndex: BuildNgramIndex(apps),
		entryCount: len(apps),
	}
	queries := []string{"fire", "fox", "edit", "code", "term", "docker", "kube"}
	b.ResetTimer()
	for b.Loop() {
		for _, q := range queries {
			idx.CandidateSet(q, 1000)
		}
	}
}

// BenchmarkScorer benchmarks the scoring engine.
func BenchmarkScorer(b *testing.B) {
	apps := generateTestApps(5000)
	idx := buildTestIndex(apps)
	scorer := NewScorer(DefaultScoringWeights(), idx)
	queries := []string{"fire", "fox", "edit", "code", "term", "docker", "kube"}
	candidates := make([]int, 1000)
	for i := range candidates {
		candidates[i] = i
	}
	b.ResetTimer()
	for b.Loop() {
		for _, q := range queries {
			scorer.ScoreBatch(candidates, q)
		}
	}
}

// BenchmarkSearch benchmarks full search.
func BenchmarkSearch(b *testing.B) {
	apps := generateTestApps(5000)
	e := NewSearchEngine(EngineOptions{
		CacheMode:     CacheModeDisabled,
		MaxCandidates: 1000,
	})
	e.BuildIndex(apps)
	queries := []string{"fire", "fox", "edit", "code", "term", "docker", "kube"}
	opts := SearchOptions{Limit: 20}
	b.ResetTimer()
	for b.Loop() {
		for _, q := range queries {
			opts.Query = q
			e.Search(opts)
		}
	}
}

// BenchmarkSearchWithFilter benchmarks search with category filter.
func BenchmarkSearchWithFilter(b *testing.B) {
	apps := generateTestApps(5000)
	e := NewSearchEngine(EngineOptions{
		CacheMode:     CacheModeDisabled,
		MaxCandidates: 1000,
	})
	e.BuildIndex(apps)
	opts := SearchOptions{
		Query:  "fire",
		Limit:  20,
		Filter: "category:network category:utility",
	}
	b.ResetTimer()
	for b.Loop() {
		e.Search(opts)
	}
}

// BenchmarkFilterEngine benchmarks filter evaluation.
func BenchmarkFilterEngine(b *testing.B) {
	apps := generateTestApps(5000)
	idx := buildTestIndex(apps)
	filter := NewFilterEngine(idx)
	filterSpec := "category:network category:utility"
	node, _ := filter.Parse(filterSpec)
	b.ResetTimer()
	for b.Loop() {
		filter.Evaluate(node)
	}
}

// BenchmarkCacheSerialize benchmarks cache serialization.
func BenchmarkCacheSerialize(b *testing.B) {
	apps := generateTestApps(5000)
	idx := buildTestIndex(apps)
	cache := NewCache(CacheModeMemory, "", "test")
	b.ResetTimer()
	for b.Loop() {
		cache.Save(idx)
	}
}

// BenchmarkLevenshteinDistance benchmarks edit distance computation.
func BenchmarkLevenshteinDistance(b *testing.B) {
	pairs := [][2]string{
		{"firefox", "fire"},
		{"editor", "edit"},
		{"terminal", "term"},
		{"docker", "dock"},
		{"kubernetes", "kube"},
		{"very long application name", "app"},
	}
	b.ResetTimer()
	for b.Loop() {
		for _, p := range pairs {
			LevenshteinDistance(p[0], p[1])
		}
	}
}

// BenchmarkSuggestions benchmarks autocomplete suggestions.
func BenchmarkSuggestions(b *testing.B) {
	apps := generateTestApps(5000)
	e := NewSearchEngine(EngineOptions{
		CacheMode:     CacheModeDisabled,
		MaxCandidates: 1000,
	})
	e.BuildIndex(apps)
	queries := []string{"fire", "vis", "doc", "kub", "ter", "edit", "net"}
	b.ResetTimer()
	for b.Loop() {
		for _, q := range queries {
			e.Suggest(q)
		}
	}
}

// BenchmarkBM25Scoring benchmarks BM25 scoring.
func BenchmarkBM25Scoring(b *testing.B) {
	apps := generateTestApps(5000)
	e := NewSearchEngine(EngineOptions{
		CacheMode:     CacheModeDisabled,
		MaxCandidates: 1000,
	})
	e.BuildIndex(apps)
	queries := []string{"firefox browser", "code editor", "container orchestration", "database sql"}
	b.ResetTimer()
	for b.Loop() {
		for _, q := range queries {
			e.Search(SearchOptions{Query: q, Limit: 20})
		}
	}
}

// Helper functions for benchmarks

func generateTestApps(n int) []types.AppmanIndex {
	names := []string{
		"Firefox", "Visual Studio Code", "Docker", "Kubernetes", "Terraform",
		"Ansible", "Vim", "Emacs", "Sublime Text", "IntelliJ IDEA",
		"Postman", "Insomnia", "TablePlus", "DBeaver", "Redis Insight",
		"K9s", "Lens", "Rancher", "Portainer", "Helm",
	}
	categories := []string{
		"utility", "network", "development", "database", "monitoring",
		"security", "editor", "terminal", "container", "cloud",
	}
	apps := make([]types.AppmanIndex, n)
	for i := 0; i < n; i++ {
		nameIdx := i % len(names)
		catIdx := i % len(categories)
		apps[i] = types.AppmanIndex{
			ID:         "app-" + string(rune('a'+i%26)) + string(rune('0'+i%10)),
			Name:       names[nameIdx] + " " + string(rune('1'+i%9)),
			Image:      "image-" + string(rune('a'+i%26)),
			Maintainer: "maintainer-" + string(rune('a'+i%26)),
			Summary:    "A " + categories[catIdx] + " tool for " + names[nameIdx],
			Links:      []types.AppmanSource{{Type: "GitHub", URL: "https://github.com/example"}},
			Categories: []string{categories[catIdx]},
		}
	}
	return apps
}

func buildTestIndex(apps []types.AppmanIndex) *SearchIndex {
	idx := &SearchIndex{
		entries:     apps,
		names:       make([]string, len(apps)),
		ids:         make([]string, len(apps)),
		summaries:   make([]string, len(apps)),
		maintainers: make([]string, len(apps)),
		categories:  make([][]string, len(apps)),
		images:      make([]string, len(apps)),
		links:       make([][]types.AppmanSource, len(apps)),
		idToIdx:     make(map[string]int),
		entryCount:  len(apps),
		ngramIndex:  BuildNgramIndex(apps),
		builtAt:     time.Now(),
	}
	for i, app := range apps {
		idx.names[i] = app.Name
		idx.ids[i] = app.ID
		idx.summaries[i] = app.Summary
		idx.maintainers[i] = app.Maintainer
		idx.categories[i] = app.Categories
		idx.images[i] = app.Image
		idx.links[i] = app.Links
		idx.idToIdx[app.ID] = i
	}
	// Build category bitsets
	categorySet := make(map[string]struct{})
	for _, app := range apps {
		for _, cat := range app.Categories {
			categorySet[cat] = struct{}{}
		}
	}
	idx.categoryBitsets = make(map[string]*BitSet)
	for cat := range categorySet {
		bs := NewBitSet(uint(idx.entryCount))
		for i, entry := range apps {
			for _, c := range entry.Categories {
				if c == cat {
					bs.Set(uint(i))
					break
				}
			}
		}
		idx.categoryBitsets[cat] = bs
	}
	return idx
}
