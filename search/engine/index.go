// Package engine provides a high-performance fuzzy search engine for Appman catalog entries.
package engine

import (
	"sync"
	"time"

	"appman/types"
	"github.com/bits-and-blooms/bitset"
)

// SearchIndex is the main searchable index structure.
// Uses Structure-of-Arrays (SoA) layout for cache locality.
type SearchIndex struct {
	// Entry data (Structure-of-Arrays for cache locality)
	entries     []types.AppmanIndex
	names       []string
	ids         []string
	summaries   []string
	maintainers []string
	categories  [][]string
	images      []string
	links       [][]types.AppmanSource

	// Index structures
	ngramOnce       sync.Once
	ngramIndex      map[uint32][]uint32 // read it with ngrams()
	categoryBitsets map[string]*BitSet
	idToIdx         map[string]int

	// BM25 statistics for relevance scoring
	// Term document frequencies per field
	nameTermFreq       map[string]int
	idTermFreq         map[string]int
	summaryTermFreq    map[string]int
	maintainerTermFreq map[string]int
	categoryTermFreq   map[string]int

	// Per-document term frequencies (for fast BM25 scoring)
	nameTermFreqs       []map[string]int
	idTermFreqs         []map[string]int
	summaryTermFreqs    []map[string]int
	maintainerTermFreqs []map[string]int

	// Category hierarchy for hierarchical filtering
	categoryTree    map[string][]string // parent -> children
	categoryParents map[string]string   // child -> parent

	// Metadata
	entryCount    int
	avgNameLen    int
	avgIDLen      int
	avgSummaryLen int
	version       string
	builtAt       time.Time
}

// ngrams returns the trigram index and builds it on first use. Only
// suggestions and CandidateSet need it, plain searches do not.
func (idx *SearchIndex) ngrams() map[uint32][]uint32 {
	idx.ngramOnce.Do(func() {
		if idx.ngramIndex == nil {
			idx.ngramIndex = BuildNgramIndex(idx.entries)
		}
	})
	return idx.ngramIndex
}

// BitSet wraps github.com/bits-and-blooms/bitset for interface compatibility.
type BitSet struct {
	BitSet *bitset.BitSet
}

// NewBitSet creates a new BitSet with the given size.
func NewBitSet(n uint) *BitSet {
	return &BitSet{bitset.New(n)}
}

// Set sets the bit at position i.
func (b *BitSet) Set(i uint) {
	b.BitSet.Set(i)
}

// Clear clears the bit at position i.
func (b *BitSet) Clear(i uint) {
	b.BitSet.Clear(i)
}

// Test tests if the bit at position i is set.
func (b *BitSet) Test(i uint) bool {
	return b.BitSet.Test(i)
}

// Intersection returns the intersection of this BitSet with another.
func (b *BitSet) Intersection(other *BitSet) *BitSet {
	return &BitSet{b.BitSet.Intersection(other.BitSet)}
}

// Union returns the union of this BitSet with another.
func (b *BitSet) Union(other *BitSet) *BitSet {
	return &BitSet{b.BitSet.Union(other.BitSet)}
}

// Difference returns the difference of this BitSet with another.
func (b *BitSet) Difference(other *BitSet) *BitSet {
	return &BitSet{b.BitSet.Difference(other.BitSet)}
}

// Count returns the number of set bits.
func (b *BitSet) Count() uint {
	return b.BitSet.Count()
}

// NextSet returns the next set bit after position i.
func (b *BitSet) NextSet(i uint) (uint, bool) {
	return b.BitSet.NextSet(i)
}

// Clone creates a copy of this BitSet.
func (b *BitSet) Clone() *BitSet {
	return &BitSet{b.BitSet.Clone()}
}

// SetRange sets all bits in the range [start, end].
func (b *BitSet) SetRange(start, end uint) {
	for i := start; i <= end; i++ {
		b.BitSet.Set(i)
	}
}
