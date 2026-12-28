// Package githubutil provides a shared GitHub API HTTP client with optional auth.
package githubutil

import (
	"errors"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"appman/internal/httpx"
	"github.com/google/go-github/v88/github"
)

var (
	configTokenMu sync.RWMutex
	configToken   string
)

// SetConfigToken stores a token from appman config.json (github_token).
// Environment variables always take precedence over this value.
func SetConfigToken(token string) {
	configTokenMu.Lock()
	defer configTokenMu.Unlock()
	configToken = strings.TrimSpace(token)
}

// TokenFromEnv returns the first non-empty token from common env vars.
func TokenFromEnv() string {
	for _, k := range []string{"GITHUB_TOKEN", "GH_TOKEN", "APPMAN_GITHUB_TOKEN"} {
		if v := strings.TrimSpace(os.Getenv(k)); v != "" {
			return v
		}
	}
	return ""
}

// Token returns the effective GitHub token: env first, then config.
func Token() string {
	if t := TokenFromEnv(); t != "" {
		return t
	}
	configTokenMu.RLock()
	defer configTokenMu.RUnlock()
	return configToken
}

// HasToken reports whether a GitHub token is available (env or config).
func HasToken() bool {
	return Token() != ""
}

// TokenSource describes where the active token came from.
func TokenSource() string {
	if TokenFromEnv() != "" {
		return "env"
	}
	configTokenMu.RLock()
	defer configTokenMu.RUnlock()
	if configToken != "" {
		return "config"
	}
	return ""
}

type bearerTransport struct {
	Token string
	Base  http.RoundTripper
}

func (t *bearerTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	r := req.Clone(req.Context())
	// The transport also sees redirected requests: send the token only to GitHub.
	if isGitHubHost(r.URL) {
		r.Header.Set("Authorization", "Bearer "+t.Token)
	}
	if r.Header.Get("Accept") == "" {
		r.Header.Set("Accept", "application/vnd.github+json")
	}
	base := t.Base
	if base == nil {
		base = http.DefaultTransport
	}
	return base.RoundTrip(r)
}

// isGitHubHost reports whether the token may be sent to u.
func isGitHubHost(u *url.URL) bool {
	host := strings.ToLower(u.Hostname())
	return u.Scheme == "https" && (host == "github.com" || host == "api.github.com")
}

// NewHTTPClient returns an HTTP client with timeout and optional Bearer token.
func NewHTTPClient(timeout time.Duration) *http.Client {
	if timeout <= 0 {
		timeout = 20 * time.Second
	}
	c := httpx.NewClient(timeout)
	if tok := Token(); tok != "" {
		c.Transport = &bearerTransport{Token: tok, Base: c.Transport}
	}
	return c
}

// NewClient returns a go-github client using NewHTTPClient.
func NewClient(timeout time.Duration) (*github.Client, error) {
	return github.NewClient(github.WithHTTPClient(NewHTTPClient(timeout)))
}

// IsRateLimit reports whether GitHub refused the request because of a rate
// limit. A second request would fail too.
func IsRateLimit(err error) bool {
	var limit *github.RateLimitError
	var abuse *github.AbuseRateLimitError
	return errors.As(err, &limit) || errors.As(err, &abuse)
}

// MaskToken returns a display-safe form of a token.
func MaskToken(token string) string {
	token = strings.TrimSpace(token)
	if token == "" {
		return "(not set)"
	}
	if len(token) <= 8 {
		return "****"
	}
	return token[:4] + "…" + token[len(token)-4:]
}
