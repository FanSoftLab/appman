package indexcache

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

// setup points the cache at a temp dir and a fake clock, and clears the memo.
func setup(t *testing.T) *time.Time {
	t.Helper()
	Dir = t.TempDir()
	clock := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	now = func() time.Time { return clock }
	t.Cleanup(func() { now = time.Now })
	resetMemo()
	return &clock
}

func resetMemo() {
	mu.Lock()
	memo = map[string]memoEntry{}
	mu.Unlock()
}

func server(t *testing.T, hits *int32, body string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(hits, 1)
		if r.Header.Get("If-None-Match") == `"v1"` {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Header().Set("ETag", `"v1"`)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestFreshCacheSkipsNetwork(t *testing.T) {
	setup(t)
	var hits int32
	srv := server(t, &hits, `[{"name":"a"}]`)

	for i := 0; i < 3; i++ {
		resetMemo() // simulate separate runs
		data, err := Fetch(context.Background(), srv.URL)
		if err != nil || string(data) != `[{"name":"a"}]` {
			t.Fatalf("run %d: %q, %v", i, data, err)
		}
	}
	if hits != 1 {
		t.Errorf("expected 1 request, got %d", hits)
	}
}

func TestStaleCacheRevalidates(t *testing.T) {
	clock := setup(t)
	var hits int32
	srv := server(t, &hits, `[1]`)

	if _, err := Fetch(context.Background(), srv.URL); err != nil {
		t.Fatal(err)
	}
	*clock = clock.Add(freshFor + time.Minute)
	resetMemo()
	data, err := Fetch(context.Background(), srv.URL)
	if err != nil || string(data) != `[1]` {
		t.Fatalf("revalidate: %q, %v", data, err)
	}
	if hits != 2 {
		t.Errorf("expected a conditional request, got %d requests", hits)
	}
}

func TestOfflineUsesStaleCopy(t *testing.T) {
	clock := setup(t)
	var hits int32
	srv := server(t, &hits, `[2]`)
	if _, err := Fetch(context.Background(), srv.URL); err != nil {
		t.Fatal(err)
	}
	srv.Close()
	*clock = clock.Add(24 * time.Hour)
	resetMemo()
	data, err := Fetch(context.Background(), srv.URL)
	if err != nil || string(data) != `[2]` {
		t.Fatalf("offline: %q, %v", data, err)
	}
}

func TestRejectsInvalidJSONAndBadURL(t *testing.T) {
	setup(t)
	var hits int32
	srv := server(t, &hits, `<html>error</html>`)
	if _, err := Fetch(context.Background(), srv.URL); err == nil {
		t.Error("expected error for invalid JSON")
	}
	for _, bad := range []string{"", "file:///etc", "ftp://x"} {
		if _, err := Fetch(context.Background(), bad); err == nil {
			t.Errorf("expected error for mirror %q", bad)
		}
	}
}
