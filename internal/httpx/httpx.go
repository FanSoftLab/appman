// Package httpx provides the HTTP transport shared by the whole application.
//
// One transport means one connection pool: parallel update checks reuse TLS
// connections instead of opening a new one per request.
package httpx

import (
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"
)

// MaxDocumentSize limits JSON documents read from the network.
const MaxDocumentSize = 32 << 20

const maxRedirects = 10

var transport = &http.Transport{
	Proxy: http.ProxyFromEnvironment,
	DialContext: (&net.Dialer{
		Timeout:   15 * time.Second,
		KeepAlive: 30 * time.Second,
	}).DialContext,
	ForceAttemptHTTP2:     true,
	MaxIdleConns:          32,
	MaxIdleConnsPerHost:   8,
	IdleConnTimeout:       60 * time.Second,
	TLSHandshakeTimeout:   15 * time.Second,
	ResponseHeaderTimeout: 30 * time.Second,
	ExpectContinueTimeout: time.Second,
}

// Transport returns the shared transport.
func Transport() http.RoundTripper { return transport }

// NewClient returns a client on the shared transport. The timeout covers the
// whole exchange including the body; 0 means no limit.
func NewClient(timeout time.Duration) *http.Client {
	return &http.Client{
		Timeout:       timeout,
		Transport:     transport,
		CheckRedirect: CheckRedirect,
	}
}

// CheckRedirect refuses redirects from https to an unencrypted URL.
func CheckRedirect(req *http.Request, via []*http.Request) error {
	if len(via) >= maxRedirects {
		return fmt.Errorf("stopped after %d redirects", maxRedirects)
	}
	if len(via) > 0 && via[len(via)-1].URL.Scheme == "https" && req.URL.Scheme != "https" {
		return errors.New("refusing redirect from https to an unencrypted URL")
	}
	return nil
}

// ReadAll reads r and fails when it holds more than limit bytes.
func ReadAll(r io.Reader, limit int64) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("response is larger than %d MB", limit>>20)
	}
	return data, nil
}
