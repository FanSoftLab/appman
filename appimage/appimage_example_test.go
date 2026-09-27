package appimage

import (
	"context"

	"appman/config"
	"appman/types"
)

// ExampleInstall demonstrates installing an AppImage from the Appman catalog.
// It shows the basic flow of creating install options and calling Install.
//
// This example requires network access to download the AppImage.
//
// Example usage:
//
//	func main() {
//	    ctx := context.Background()
//	    cfg, _ := config.NewAppmanDefaultConfig()
//	    options := types.InstallOptions{
//	        Name:       "firefox",
//	        Executable: "firefox",
//	    }
//	    err := Install(ctx, options, *cfg)
//	    if err != nil {
//	        log.Fatal(err)
//	    }
//	}
func ExampleInstall() {
	// This example requires network access to download from the catalog
	_ = Install
	// Output:
	// (requires network)
}

// ExampleUpdate demonstrates updating a single AppImage.
// It shows how to create update options and call Update.
//
// This example requires an existing installation of the specified AppImage.
//
// Example usage:
//
//	func main() {
//	    ctx := context.Background()
//	    cfg, _ := config.NewAppmanDefaultConfig()
//	    options := types.Options{
//	        Name:       "firefox",
//	        Executable: "firefox",
//	    }
//	    err := Update(ctx, options, *cfg)
//	    if err != nil {
//	        log.Fatal(err)
//	    }
//	}
func ExampleUpdate() {
	// This example requires an installed AppImage to update
	_ = Update
	// Output:
	// (requires existing installation)
}

// ExampleUpgrade demonstrates updating all installed AppImages.
// It iterates through all installed applications and attempts to update each.
//
// This example requires existing AppImage installations.
//
// Example usage:
//
//	func main() {
//	    cfg, _ := config.NewAppmanDefaultConfig()
//	    updated, err := Upgrade(context.Background(), *cfg, false)
//	    if err != nil {
//	        log.Fatal(err)
//	    }
//	    fmt.Printf("Updated: %v\n", updated)
//	}
func ExampleUpgrade() {
	// This example requires installed AppImages
	_ = Upgrade
	// Output:
	// (requires existing installations)
}

// ExampleRemove demonstrates removing an installed AppImage.
// It removes the AppImage file, desktop entry, icons, symlinks, and index.
//
// This example requires an existing installation of the specified AppImage.
//
// Example usage:
//
//	func main() {
//	    cfg, _ := config.NewAppmanDefaultConfig()
//	    options := types.RemoveOptions{Executable: "firefox"}
//	    err := Remove(options, *cfg)
//	    if err != nil {
//	        log.Fatal(err)
//	    }
//	}
func ExampleRemove() {
	// This example requires an installed AppImage to remove
	_ = Remove
	// Output:
	// (requires existing installation)
}

// ExampleList demonstrates listing installed AppImages.
// It walks the index store and returns executable names.
//
// Example usage:
//
//	func main() {
//	    cfg, _ := config.NewAppmanDefaultConfig()
//	    apps, err := List(*cfg)
//	    if err != nil {
//	        log.Fatal(err)
//	    }
//	    for _, app := range apps {
//	        fmt.Println(app.Executable)
//	    }
//	}
func ExampleList() {
	// This example works without network but requires existing installations
	_ = List
	// Output:
	// (requires existing installations)
}
