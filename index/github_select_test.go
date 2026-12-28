package index

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strings"
	"testing"

	"appman/config"
	"appman/internal/helpers"
	"appman/internal/httpx"
	"appman/types"
	"github.com/google/go-github/v88/github"
)

func TestPickSkipsForeignArch(t *testing.T) {
	foreign, plain := "App-1.1.0-arm64.AppImage", "App-1.1.0.AppImage"
	if runtime.GOARCH == "arm64" {
		foreign = "App-1.1.0-x86_64.AppImage"
	}
	assets := []*github.ReleaseAsset{{Name: &foreign}, {Name: &plain}}
	for _, previous := range []string{"", "App-1.0.0.AppImage"} {
		got := pickBestGitHubAsset(assets, previous, helpers.DeriveAssetPattern(previous))
		if got.GetName() != plain {
			t.Errorf("previous %q: picked %q", previous, got.GetName())
		}
	}
	if got := pickBestGitHubAsset(assets[:1], "", nil); got != nil {
		t.Errorf("picked %q for another CPU", got.GetName())
	}
}

// serveGitHub answers every GitHub request with status and body, and counts them.
func serveGitHub(t *testing.T, status int, header http.Header, body string) *int {
	t.Helper()
	count := new(int)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		*count++
		for k, v := range header {
			w.Header()[k] = v
		}
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	transport, ok := httpx.Transport().(*http.Transport)
	if !ok {
		t.Fatal("unexpected transport type")
	}
	transport.DialTLSContext = func(ctx context.Context, network, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, network, server.Listener.Addr().String())
	}
	t.Cleanup(func() {
		transport.DialTLSContext = nil
		transport.CloseIdleConnections()
		server.Close()
	})
	return count
}

// A single release without an AppImage used to repeat the release prompt forever.
func TestSurveyWithoutAppImage(t *testing.T) {
	serveGitHub(t, http.StatusOK, nil, `[{"tag_name":"v1","assets":[{"name":"src.tar.gz"}]}]`)
	_, err := GitHubSurveyUserReleases(context.Background(), types.InstallOptions{From: "o/r"}, config.Store{})
	if err == nil || !strings.Contains(err.Error(), "no AppImage") {
		t.Errorf("error = %v", err)
	}
}

func TestRateLimitStopsAfterOneRequest(t *testing.T) {
	count := serveGitHub(t, http.StatusForbidden, http.Header{
		"X-Ratelimit-Limit": {"60"}, "X-Ratelimit-Remaining": {"0"}, "X-Ratelimit-Reset": {"4102444800"},
	}, `{"message":"API rate limit exceeded"}`)
	if _, err := GitHubFetchLatestRelease(context.Background(), "o/limited", ""); err == nil {
		t.Error("expected an error")
	}
	if *count != 1 {
		t.Errorf("%d requests, want 1", *count)
	}
}
