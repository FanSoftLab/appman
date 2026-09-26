// Package helpers provides shared utility functions used across the appman application.
// It includes interactive survey prompts, file operations, network checks,
// architecture filtering, and asset management utilities.
//
// This package is internal and not intended for external use.
//
// Key utilities:
//   - Survey helpers: Prompt wrappers for confirm, select, input with validation
//   - File operations: CopyFile, CheckIfFileExists, CheckIfDirectoryExists, CheckIfSymlinkExists
//   - Network: CheckIfOnline for connectivity detection
//   - Architecture: FilterAssetsByArch for matching AppImage assets to system architecture
//   - Progress: Progress bar integration with tui
package helpers

import "appman/logging"

var logger = logging.GetLogger()
