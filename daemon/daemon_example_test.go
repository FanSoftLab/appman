package daemon

// ExampleSync demonstrates starting the zapd daemon synchronization loop.
// Note: This example blocks until a termination signal is received.
func ExampleSync() {
	// This example is illustrative - actual usage blocks until SIGINT/SIGTERM
	// updater := func() ([]string, error) {
	//     cfg := config.NewZapDefaultConfig()
	//     return appimage.Upgrade(context.Background(), *cfg, true)
	// }
	// Sync(updater)
	_ = Sync
	// Output:
	// (blocks until signal)
}
