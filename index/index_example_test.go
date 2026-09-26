package index

// ExampleGetAppmanReleases demonstrates fetching release metadata from the Zap catalog.
// Note: This example requires network access and a valid catalog entry.
func ExampleGetAppmanReleases() {
	// This example is illustrative - actual usage requires network access
	// cfg := config.NewZapDefaultConfig()
	// releases, err := GetAppmanReleases(context.Background(), "firefox", *cfg)
	// if err != nil {
	//     log.Fatal(err)
	// }
	// fmt.Printf("Found %d releases for firefox\n", len(releases.Releases))
	_ = GetAppmanReleases
	// Output:
	// (requires network)
}

// ExampleAppmanSurveyUserReleases demonstrates the interactive release selection flow.
// Note: This example requires network access and user interaction.
func ExampleAppmanSurveyUserReleases() {
	// This example is illustrative - actual usage requires network access and TTY
	// options := types.InstallOptions{Name: "firefox", Executable: "firefox"}
	// cfg := config.NewZapDefaultConfig()
	// asset, err := AppmanSurveyUserReleases(context.Background(), options, *cfg)
	// if err != nil {
	//     log.Fatal(err)
	// }
	// fmt.Printf("Selected: %s (%s)\n", asset.Name, asset.Size)
	_ = AppmanSurveyUserReleases
	// Output:
	// (requires network and TTY)
}

// ExampleGitHubSurveyUserReleases demonstrates the interactive GitHub release selection.
// Note: This example requires network access and user interaction.
func ExampleGitHubSurveyUserReleases() {
	// This example is illustrative - actual usage requires network access and TTY
	// options := types.InstallOptions{From: "vscodium/vscodium", Executable: "vscodium", FromGithub: true}
	// cfg := config.NewZapDefaultConfig()
	// asset, err := GitHubSurveyUserReleases(context.Background(), options, *cfg)
	// if err != nil {
	//     log.Fatal(err)
	// }
	// fmt.Printf("Selected: %s (%s)\n", asset.Name, asset.Size)
	_ = GitHubSurveyUserReleases
	// Output:
	// (requires network and TTY)
}
