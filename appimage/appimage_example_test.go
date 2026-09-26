package appimage

// ExampleInstall demonstrates installing an AppImage from the Zap catalog.
// Note: This example requires network access and a valid configuration.
func ExampleInstall() {
	// This example is illustrative - actual usage requires network access
	// options := types.InstallOptions{
	//     Name:       "firefox",
	//     Executable: "firefox",
	// }
	// cfg := config.NewZapDefaultConfig()
	// err := Install(options, *cfg)
	// if err != nil {
	//     log.Fatal(err)
	// }
	_ = Install
	// Output:
	// (requires network)
}

// ExampleUpdate demonstrates updating a single AppImage.
// Note: This example requires an existing installation.
func ExampleUpdate() {
	// This example is illustrative - requires an installed AppImage
	// options := types.Options{
	//     Name:       "firefox",
	//     Executable: "firefox",
	// }
	// cfg := config.NewZapDefaultConfig()
	// err := Update(options, *cfg)
	// if err != nil {
	//     log.Fatal(err)
	// }
	_ = Update
	// Output:
	// (requires existing installation)
}

// ExampleUpgrade demonstrates updating all installed AppImages.
// Note: This example requires existing installations.
func ExampleUpgrade() {
	// This example is illustrative - requires installed AppImages
	// cfg := config.NewZapDefaultConfig()
	// updated, err := Upgrade(*cfg, false)
	// if err != nil {
	//     log.Fatal(err)
	// }
	// fmt.Printf("Updated: %v\n", updated)
	_ = Upgrade
	// Output:
	// (requires existing installations)
}

// ExampleRemove demonstrates removing an installed AppImage.
// Note: This example requires an existing installation.
func ExampleRemove() {
	// This example is illustrative - requires an installed AppImage
	// options := types.RemoveOptions{Executable: "firefox"}
	// cfg := config.NewZapDefaultConfig()
	// err := Remove(options, *cfg)
	// if err != nil {
	//     log.Fatal(err)
	// }
	_ = Remove
	// Output:
	// (requires existing installation)
}

// ExampleList demonstrates listing installed AppImages.
func ExampleList() {
	// This example is illustrative
	// cfg := config.NewZapDefaultConfig()
	// apps, err := List(*cfg, false)
	// if err != nil {
	//     log.Fatal(err)
	// }
	// for _, app := range apps {
	//     fmt.Println(app)
	// }
	_ = List
	// Output:
	// (requires existing installations)
}
