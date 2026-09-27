// Package search provides interactive fuzzy search for AppImages in the Appman index.
// It fetches the index from the configured mirror, presents a fuzzy finder interface
// for users to discover and select applications, and displays detailed information
// including summaries, maintainers, and installation commands.
package search

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"appman/tui"
	"appman/types"
	"github.com/ktr0731/go-fuzzyfinder"
)

func splitByWidth(str string, size int) []string {
	strLength := len(str)

	var splitted []string

	var stop int
	for i := 0; i < strLength; i += size {
		stop = i + size
		if stop > strLength {
			stop = strLength
		}

		splitted = append(splitted, str[i:stop])
	}

	return splitted
}

// WithCli launches an interactive fuzzy search for AppImages in the Appman catalog.
// It fetches the index from the provided mirror URL, presents a fuzzy finder
// with preview window showing app details (name, maintainer, summary, links),
// and prints the selected app's information with the installation command.
//
// Parameters:
//   - mirror: The base URL of the Appman catalog mirror (e.g., "https://g.srev.in/get-appimage").
//
// Returns an error if the index cannot be fetched or parsed, or if the fuzzy finder fails.
// Returns nil on successful selection (the result is printed to stdout).
func WithCli(mirror string) error {
	return WithCliAndName(mirror, "")
}

// WithCliAndName launches an interactive fuzzy search for AppImages in the Appman catalog.
// If name is provided, it searches for the app by name directly without the fuzzy finder.
// It fetches the index from the provided mirror URL, presents a fuzzy finder
// with preview window showing app details (name, maintainer, summary, links),
// and prints the selected app's information with the installation command.
//
// Parameters:
//   - mirror: The base URL of the Appman catalog mirror (e.g., "https://g.srev.in/get-appimage").
//   - name: Optional app name to search for directly.
//
// Returns an error if the index cannot be fetched or parsed, or if the fuzzy finder fails.
// Returns nil on successful selection (the result is printed to stdout).
func WithCliAndName(mirror, name string) error {
	targetURL := fmt.Sprintf("%s/%s", mirror, "index.min.json")
	logger.Debugf("Fetching %s", targetURL)

	// Validate URL to prevent SSRF (G107)
	parsedURL, err := url.Parse(targetURL)
	if err != nil {
		return fmt.Errorf("invalid URL: %w", err)
	}

	if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		return fmt.Errorf("unsupported URL scheme: %s", parsedURL.Scheme)
	}

	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, targetURL, nil)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("execute request: %w", err)
	}

	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read response: %w", err)
	}

	var apps []types.AppmanIndex

	err = json.Unmarshal(body, &apps)
	if err != nil {
		return fmt.Errorf("unmarshal response: %w", err)
	}

	// If name is provided, search directly without fuzzy finder
	if name != "" {
		return searchByName(apps, name)
	}

	idx, err := fuzzyfinder.Find(
		apps,
		func(i int) string {
			return apps[i].Name
		},
		fuzzyfinder.WithPreviewWindow(func(i, w, _ int) string {
			if i == -1 {
				return ""
			}

			app := apps[i]
			summaryLinks := ""
			summaryFormattedArray := splitByWidth(app.Summary, w/2-4)
			summaryFormatted := strings.Join(summaryFormattedArray, "\n")

			for i := range app.Links {
				summaryLinks += fmt.Sprintf("- %s: %s\n", app.Links[i].Type, app.Links[i].URL)
			}

			return fmt.Sprintf("%s \nsubmitted by %s\n%s\n\n%s",
				app.Name,
				app.Maintainer,
				summaryFormatted,
				summaryLinks)
		}))
	if err != nil {
		return fmt.Errorf("fuzzy find: %w", err)
	}

	userSelectedApp := apps[idx]
	fmt.Printf("%s by %s\n%s\n\nInstall it by\n%s\n",
		tui.Green(userSelectedApp.Name),
		tui.Yellow(userSelectedApp.Maintainer),
		userSelectedApp.Summary,
		tui.Green("appman install "+strings.ToLower(userSelectedApp.Name)))

	return nil
}

// searchByName searches for an app by name (case-insensitive) and prints its details.
// Returns an error if no app is found with the given name.
func searchByName(apps []types.AppmanIndex, name string) error {
	nameLower := strings.ToLower(name)
	for _, app := range apps {
		if strings.ToLower(app.Name) == nameLower {
			fmt.Printf("%s by %s\n%s\n\nInstall it by\n%s\n",
				tui.Green(app.Name),
				tui.Yellow(app.Maintainer),
				app.Summary,
				tui.Green("appman install "+strings.ToLower(app.Name)))
			return nil
		}
	}
	return fmt.Errorf("app %q not found in index", name)
}
