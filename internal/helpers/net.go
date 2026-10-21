// Package helpers provides shared utility functions used across the appman application.
// It includes interactive survey prompts, file operations, network checks,
// architecture filtering, and asset management utilities.
//
// This package is internal and not intended for external use.
package helpers

import (
	"context"
	"net/http"
	"time"
)

// CheckIfOnline checks for internet connectivity by making an HTTP request to icanhazip.com.
// It returns true if the request succeeds (no error), false otherwise.
// This is used by the daemon to wait for network availability before checking for updates.
//
// Returns true if online, false if offline or request fails.
func CheckIfOnline() bool {
	// https://dev.to/obnoxiousnerd/check-if-user-is-connected-to-the-internet-in-go-1hk6
	// Make a request to icanhazip.com
	// We need the error only, nothing else :)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://icanhazip.com/", nil)
	if err != nil {
		return false
	}

	resp, err := (&http.Client{
		Transport: &http.Transport{
			MaxIdleConnsPerHost: 100,
		},
	}).Do(req)
	if err == nil {
		_ = resp.Body.Close()
		return true
	}
	// if the "return statement" in the if didn't executed,
	// this one will execute surely
	return false
}
