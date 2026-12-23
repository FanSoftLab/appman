package httpx

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func TestCheckRedirect(t *testing.T) {
	req := func(raw string) *http.Request {
		u, err := url.Parse(raw)
		if err != nil {
			t.Fatal(err)
		}
		return &http.Request{URL: u}
	}
	if err := CheckRedirect(req("http://b/x"), []*http.Request{req("https://a/x")}); err == nil {
		t.Error("https to http redirect must be refused")
	}
	if err := CheckRedirect(req("https://b/x"), []*http.Request{req("https://a/x")}); err != nil {
		t.Errorf("https to https: %v", err)
	}
	if err := CheckRedirect(req("http://b/x"), []*http.Request{req("http://a/x")}); err != nil {
		t.Errorf("http to http: %v", err)
	}
}

func TestReadAllLimit(t *testing.T) {
	if _, err := ReadAll(strings.NewReader("12345"), 4); err == nil {
		t.Error("expected an error above the limit")
	}
	if b, err := ReadAll(strings.NewReader("1234"), 4); err != nil || string(b) != "1234" {
		t.Errorf("got %q, %v", b, err)
	}
}
