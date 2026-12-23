package githubutil

import (
	"net/http"
	"testing"
)

type recorder struct{ auth string }

func (r *recorder) RoundTrip(req *http.Request) (*http.Response, error) {
	r.auth = req.Header.Get("Authorization")
	return &http.Response{StatusCode: http.StatusOK, Body: http.NoBody, Request: req}, nil
}

func TestTokenOnlyForGitHub(t *testing.T) {
	for url, want := range map[string]string{
		"https://api.github.com/repos/o/r":    "Bearer secret",
		"http://api.github.com/repos/o/r":     "",
		"https://evil.example/api.github.com": "",
		"https://api.github.com.evil.example": "",
	} {
		rec := &recorder{}
		req, err := http.NewRequest(http.MethodGet, url, nil)
		if err != nil {
			t.Fatal(err)
		}
		resp, err := (&bearerTransport{Token: "secret", Base: rec}).RoundTrip(req)
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
		if rec.auth != want {
			t.Errorf("%s: Authorization = %q, want %q", url, rec.auth, want)
		}
	}
}
