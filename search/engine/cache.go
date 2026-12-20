// Package engine provides a high-performance fuzzy search engine for Appman catalog entries.
package engine

import (
	"appman/internal/sanitize"
	"os"
	"path/filepath"
	"time"

	"github.com/vmihailenco/msgpack/v5"
)

// Cache handles index persistence.
type Cache struct {
	mode     CacheMode
	memCache *SearchIndex
	filePath string
	version  string
}

// CacheHeader stores metadata about the cached index.
type CacheHeader struct {
	Version    string
	EntryCount int
	BuiltAt    time.Time
	SchemaVer  int
}

// CurrentSchemaVersion is the cache schema version.
const CurrentSchemaVersion = 1

// NewCache creates a new cache instance.
func NewCache(mode CacheMode, filePath, version string) *Cache {
	c := &Cache{
		mode:     mode,
		filePath: filePath,
		version:  version,
	}
	if mode == CacheModeMemory {
		c.memCache = nil // Will be set after build
	}
	return c
}

// Load loads the index from cache.
// Returns (index, fromCache, error).
func (c *Cache) Load() (*SearchIndex, bool, error) {
	switch c.mode {
	case CacheModeFile:
		return c.loadFromFile()
	case CacheModeMemory:
		return c.memCache, c.memCache != nil, nil
	default:
		return nil, false, nil
	}
}

// loadFromFile loads the index from a MessagePack file.
func (c *Cache) loadFromFile() (*SearchIndex, bool, error) {
	if c.filePath == "" {
		return nil, false, nil
	}

	data, err := os.ReadFile(c.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, false, nil
		}
		return nil, false, err
	}

	if len(data) == 0 {
		return nil, false, nil
	}

	// Decode header first
	var header CacheHeader
	// The file format: [header][index]
	// We'll decode as a tuple
	var decoded []interface{}
	if err := msgpack.Unmarshal(data, &decoded); err != nil {
		// Corrupted cache - invalidate and rebuild
		_ = os.Remove(c.filePath)
		return nil, false, nil
	}

	if len(decoded) < 2 {
		return nil, false, nil
	}

	// Decode header
	headerData, _ := msgpack.Marshal(decoded[0])
	if err := msgpack.Unmarshal(headerData, &header); err != nil {
		_ = os.Remove(c.filePath)
		return nil, false, nil
	}

	// Validate version
	if header.Version != c.version || header.SchemaVer != CurrentSchemaVersion {
		// Version mismatch - invalidate
		_ = os.Remove(c.filePath)
		return nil, false, nil
	}

	// Decode index
	indexData, _ := msgpack.Marshal(decoded[1])
	var idx SearchIndex
	if err := msgpack.Unmarshal(indexData, &idx); err != nil {
		_ = os.Remove(c.filePath)
		return nil, false, nil
	}

	// The cache may predate input cleaning: clean entries again on load.
	sanitize.Struct(&idx)
	return &idx, true, nil
}

// Save saves the index to cache.
func (c *Cache) Save(idx *SearchIndex) error {
	if c.mode == CacheModeDisabled || idx == nil {
		return nil
	}

	switch c.mode {
	case CacheModeFile:
		return c.saveToFile(idx)
	case CacheModeMemory:
		c.memCache = idx
		return nil
	}
	return nil
}

// saveToFile saves the index to a MessagePack file.
func (c *Cache) saveToFile(idx *SearchIndex) error {
	if c.filePath == "" {
		return nil
	}

	// Ensure directory exists
	dir := filepath.Dir(c.filePath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	// Create header
	header := CacheHeader{
		Version:    c.version,
		EntryCount: idx.entryCount,
		BuiltAt:    idx.builtAt,
		SchemaVer:  CurrentSchemaVersion,
	}

	// Encode as [header, index] tuple
	data, err := msgpack.Marshal([]interface{}{header, idx})
	if err != nil {
		return err
	}

	// Write atomically using temp file
	tmpPath := c.filePath + ".tmp"
	if err := os.WriteFile(tmpPath, data, 0o644); err != nil {
		return err
	}

	return os.Rename(tmpPath, c.filePath)
}

// Invalidate removes the cache.
func (c *Cache) Invalidate() error {
	if c.mode == CacheModeFile && c.filePath != "" {
		c.memCache = nil
		return os.Remove(c.filePath)
	}
	c.memCache = nil
	return nil
}

// SetMemoryCache sets the in-memory cache (for CacheModeMemory).
func (c *Cache) SetMemoryCache(idx *SearchIndex) {
	if c.mode == CacheModeMemory {
		c.memCache = idx
	}
}

// GetMemoryCache returns the in-memory cache.
func (c *Cache) GetMemoryCache() *SearchIndex {
	return c.memCache
}

// ComputeIndexVersion computes a version hash from the source data.
func ComputeIndexVersion(data []byte) string {
	// Simple hash - in production could use xxhash or similar
	h := uint32(fnvOffset32)
	for _, b := range data {
		h = (h ^ uint32(b)) * uint32(fnvPrime32)
	}
	return string(rune(h))
}
