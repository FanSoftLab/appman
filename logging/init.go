// Package logging provides a centralized logger instance for the appman application.
// By default logs go ONLY to ~/.config/appman/appman.log — not to the terminal.
// Set APPMAN_DEBUG=1 to also print debug logs to stderr.
package logging

import (
	"io"
	"os"
	"path/filepath"
)

// shared is the global logger instance for the application.
var shared *Logger

// GetLogger returns the shared logger. Terminal is unused unless APPMAN_DEBUG=1.
func GetLogger() *Logger {
	if shared != nil {
		return shared
	}

	debug := os.Getenv("APPMAN_DEBUG") == "1"

	configDir, err := getConfigDir()
	var logFile *os.File
	if err == nil {
		_ = os.MkdirAll(configDir, 0o755)
		logPath := filepath.Join(configDir, "appman.log")
		logFile, _ = os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
		if logFile != nil {
			_ = logFile.Chmod(0o600) // older versions created it readable for everyone
		}
	}

	var writers []io.Writer
	if logFile != nil {
		writers = append(writers, logFile)
	}
	if debug {
		writers = append(writers, os.Stderr)
	}
	// Without writers MultiWriter discards everything.
	shared = New(io.MultiWriter(writers...), debug)

	return shared
}

func getConfigDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "appman"), nil
}
