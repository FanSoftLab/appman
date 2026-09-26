package index

import (
	"context"

	"appman/config"
	"appman/types"
)

// ExampleGetAppmanReleases demonstrates fetching release metadata from the Appman catalog.
// It retrieves all releases for an application including version tags, assets, and metadata.
//
// This example requires network access to the Appman catalog.
//
// Example usage:
//
//	func main() {
//	    ctx := context.Background()
//	    cfg, _ := config.NewAppmanDefaultConfig()
//	    releases, err := GetAppmanReleases(ctx, "firefox", *cfg)
//	    if err != nil {
//	        log.Fatal(err)
//	    }
//	    fmt.Printf("Found %d releases for firefox\n", len(releases.Releases))
//	    for _, r := range releases.Releases {
//	        fmt.Printf("  %s (%s)\n", r.Tag, r.PublishedAt)
//	    }
//	}
func ExampleGetAppmanReleases() {
	// This example requires network access to the Appman catalog
	_ = GetAppmanReleases
	// Output:
	// (requires network)
}

// ExampleAppmanSurveyUserReleases demonstrates the interactive release selection flow.
// It fetches releases from the Appman catalog and presents a fuzzy finder
// for the user to select a version and architecture-specific asset.
//
// This example requires network access and a TTY for interactive prompts.
//
// Example usage:
//
//	func main() {
//	    ctx := context.Background()
//	    cfg, _ := config.NewAppmanDefaultConfig()
//	    options := types.InstallOptions{Name: "firefox", Executable: "firefox"}
//	    asset, err := AppmanSurveyUserReleases(ctx, options, *cfg)
//	    if err != nil {
//	        log.Fatal(err)
//	    }
//	    fmt.Printf("Selected: %s (%s)\n", asset.Name, asset.Size)
//	}
func ExampleAppmanSurveyUserReleases() {
	// This example requires network access and TTY for interactive prompts
	_ = AppmanSurveyUserReleases
	// Output:
	// (requires network and TTY)
}

// ExampleGitHubSurveyUserReleases demonstrates the interactive GitHub release selection.
// It fetches releases from a GitHub repository and presents a fuzzy finder
// for the user to select a release and AppImage asset.
//
// This example requires network access to GitHub API and a TTY for interactive prompts.
//
// Example usage:
//
//	func main() {
//	    ctx := context.Background()
//	    cfg, _ := config.NewAppmanDefaultConfig()
//	    options := types.InstallOptions{From: "vscodium/vscodium", Executable: "vscodium", FromGithub: true}
//	    asset, err := GitHubSurveyUserReleases(ctx, options, *cfg)
//	    if err != nil {
//	        log.Fatal(err)
//	    }
//	    fmt.Printf("Selected: %s (%s)\n", asset.Name, asset.Size)
//	}
func ExampleGitHubSurveyUserReleases() {
	// This example requires network access to GitHub API and TTY for interactive prompts
	_ = GitHubSurveyUserReleases
	// Output:
	// (requires network and TTY)
}
