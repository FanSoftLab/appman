// Package engine provides a high-performance fuzzy search engine for Appman catalog entries.
package engine

import (
	"time"

	"github.com/bits-and-blooms/bitset"
	"appman/types"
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
	ngramIndex       map[uint32][]uint32
	categoryBitsets  map[string]*BitSet
	idToIdx          map[string]int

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
	entryCount  int
	avgNameLen  int
	avgIDLen    int
	avgSummaryLen int
	version     string
	builtAt     time.Time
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