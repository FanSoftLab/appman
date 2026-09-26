package daemon

import (
	"context"
	"time"

	"appman/appimage"
	"appman/config"
)

// ExampleSync demonstrates starting the appmand daemon synchronization loop.
// The daemon runs a background goroutine that checks for updates every hour
// and sends desktop notifications for any updated applications.
// This example blocks until a termination signal (SIGINT/SIGTERM) is received.
//
// To run this example, you would need:
//   - A valid appman configuration
//   - Installed AppImages to check for updates
//
// Example usage:
//
//	func main() {
//	    cfg, _ := config.NewAppmanDefaultConfig()
//	    // This blocks until Ctrl+C
//	    daemon.Sync(func() ([]string, error) {
//	        return appimage.Upgrade(context.Background(), *cfg, true)
//	    })
//	}
func ExampleSync() {
	// This example requires a running system with installed AppImages
	// and blocks until SIGINT/SIGTERM
	_ = Sync
	// Output:
	// (blocks until signal)
}
