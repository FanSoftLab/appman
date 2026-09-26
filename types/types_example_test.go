package types

// ExampleZapReleases_GetReleasesArray demonstrates getting release tags.
func ExampleZapReleases_GetReleasesArray() {
	releases := ZapReleases{
		Releases: map[int]ZapRelease{
			0: {Tag: "v2.0.0"},
			1: {Tag: "v1.5.0"},
			2: {Tag: "v1.0.0"},
		},
	}
	tags := releases.GetReleasesArray()
	_ = tags
	// Output:
	// [v2.0.0 v1.5.0 v1.0.0]
}

// ExampleZapReleases_GetLatestRelease demonstrates getting the latest release tag.
func ExampleZapReleases_GetLatestRelease() {
	releases := ZapReleases{
		Releases: map[int]ZapRelease{
			0: {Tag: "v2.0.0"},
			1: {Tag: "v1.5.0"},
		},
	}
	latest := releases.GetLatestRelease()
	_ = latest
	// Output:
	// v2.0.0
}

// ExampleZapReleases_GetAssetsFromTag demonstrates getting assets for a specific tag.
func ExampleZapReleases_GetAssetsFromTag() {
	releases := ZapReleases{
		Releases: map[int]ZapRelease{
			0: {
				Tag: "v2.0.0",
				Assets: map[string]AppmanDlAsset{
					"x86_64": {Name: "app-x86_64.AppImage", Download: "https://example.com/app-x86_64.AppImage", Size: "50 MB"},
				},
			},
		},
	}

	assets, err := releases.GetAssetsFromTag("v2.0.0")
	if err != nil {
		return
	}

	_ = assets
	// Output:
	// map[x86_64:{app-x86_64.AppImage https://example.com/app-x86_64.AppImage 50 MB}]
}

// ExampleAppmanDlAsset_GetBaseName demonstrates extracting the base filename.
func ExampleAppmanDlAsset_GetBaseName() {
	asset := AppmanDlAsset{
		Name:     "app-x86_64.AppImage",
		Download: "https://example.com/app-x86_64.AppImage",
		Size:     "50 MB",
	}
	baseName := asset.GetBaseName()
	_ = baseName
	// Output:
	// app-x86_64.AppImage
}
