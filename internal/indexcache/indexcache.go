// Package indexcache downloads the catalog index (index.min.json) once and
// keeps it on disk.
//
// The index is about 1 MB and changes rarely, but search, catalog list and
// install all need it. A copy younger than freshFor is used without a
// request; an older copy is revalidated with If-None-Match/If-Modified-Since
// (the server answers 304 with no body). When the network fails, a stale copy
// is still used, so search works offline.
package indexcache

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/adrg/xdg"
)

const (
	// freshFor matches the mirror's Cache-Control max-age.
	freshFor     = 10 * time.Minute
	fetchTimeout = 30 * time.Second
	maxIndexSize = 64 << 20
)

type meta struct {
	URL          string    `json:"url"`
	ETag         string    `json:"etag,omitempty"`
	LastModified string    `json:"last_modified,omitempty"`
	FetchedAt    time.Time `json:"fetched_at"`
}

var (
	mu   sync.Mutex
	memo = map[string][]byte{} // per process: one read per URL

	// Dir is the cache directory. Tests may change it.
	Dir    = filepath.Join(xdg.CacheHome, "appman")
	client = &http.Client{Timeout: fetchTimeout}
	now    = time.Now
)

// URL returns the index URL for a mirror root.
func URL(mirrorRoot string) string {
	return strings.TrimRight(strings.TrimSpace(mirrorRoot), "/") + "/index.min.json"
}

// Fetch returns the raw index for mirrorRoot, from memory, disk or network.
func Fetch(ctx context.Context, mirrorRoot string) ([]byte, error) {
	target := URL(mirrorRoot)
	u, err := url.Parse(target)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, fmt.Errorf("invalid catalog mirror %q", mirrorRoot)
	}

	mu.Lock()
	defer mu.Unlock()
	if data, ok := memo[target]; ok {
		return data, nil
	}

	dataPath, metaPath := paths(target)
	cached, m := readCache(dataPath, metaPath, target)
	if cached != nil && now().Sub(m.FetchedAt) < freshFor {
		memo[target] = cached
		return cached, nil
	}

	data, newMeta, err := download(ctx, target, cached, m)
	if err != nil {
		if cached != nil {
			// Offline or mirror down: a stale index is better than none.
			memo[target] = cached
			return cached, nil
		}
		return nil, err
	}
	writeCache(dataPath, metaPath, data, newMeta)
	memo[target] = data
	return data, nil
}

func download(ctx context.Context, target string, cached []byte, m meta) ([]byte, meta, error) {
	ctx, cancel := context.WithTimeout(ctx, fetchTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, meta{}, fmt.Errorf("create request: %w", err)
	}
	if cached != nil {
		if m.ETag != "" {
			req.Header.Set("If-None-Match", m.ETag)
		}
		if m.LastModified != "" {
			req.Header.Set("If-Modified-Since", m.LastModified)
		}
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, meta{}, fmt.Errorf("fetch catalog index: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	switch {
	case resp.StatusCode == http.StatusNotModified && cached != nil:
		m.FetchedAt = now()
		return cached, m, nil
	case resp.StatusCode != http.StatusOK:
		return nil, meta{}, fmt.Errorf("catalog returned HTTP %d", resp.StatusCode)
	}

	data, err := io.ReadAll(io.LimitReader(resp.Body, maxIndexSize+1))
	if err != nil {
		return nil, meta{}, fmt.Errorf("read catalog response: %w", err)
	}
	if len(data) > maxIndexSize {
		return nil, meta{}, errors.New("catalog index is too large")
	}
	if !json.Valid(data) {
		return nil, meta{}, errors.New("catalog index is not valid JSON")
	}
	return data, meta{
		URL:          target,
		ETag:         resp.Header.Get("ETag"),
		LastModified: resp.Header.Get("Last-Modified"),
		FetchedAt:    now(),
	}, nil
}

func paths(target string) (data, metaFile string) {
	sum := sha256.Sum256([]byte(target))
	base := filepath.Join(Dir, "index-"+hex.EncodeToString(sum[:6]))
	return base + ".json", base + ".meta.json"
}

func readCache(dataPath, metaPath, target string) ([]byte, meta) {
	var m meta
	raw, err := os.ReadFile(metaPath)
	if err != nil || json.Unmarshal(raw, &m) != nil || m.URL != target {
		return nil, meta{}
	}
	data, err := os.ReadFile(dataPath)
	if err != nil || !json.Valid(data) {
		return nil, meta{}
	}
	return data, m
}

// writeCache stores data and meta; failures only cost a download next time.
func writeCache(dataPath, metaPath string, data []byte, m meta) {
	if err := os.MkdirAll(Dir, 0o700); err != nil {
		return
	}
	raw, err := json.Marshal(m)
	if err != nil {
		return
	}
	if writeAtomic(dataPath, data) == nil {
		_ = writeAtomic(metaPath, raw)
	}
}

func writeAtomic(path string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
