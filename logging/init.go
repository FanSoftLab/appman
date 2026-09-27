// Package logging provides a centralized logger instance for the appman application.
// It uses the withmandala/go-log library with color support and optional debug mode
// controlled by the APPMAN_DEBUG environment variable.
//
// The logger is a singleton - GetLogger() returns the same instance across the application.
// Debug mode enables detailed logging for troubleshooting.
//
// Usage:
//
//	logger := logging.GetLogger()
//	logger.Info("Starting application")
//	logger.Debugf("Debug info: %s", details)
//	logger.Warnf("Warning: %v", err)
//	logger.Errorf("Error: %v", err)
//
// Environment variables:
//   - APPMAN_DEBUG=1: Enable debug level logging
package logging

import (
	"io"
	"os"
	"path/filepath"

	"github.com/withmandala/go-log"
)

// Logger is the global logger instance for the application.
// Initialized by GetLogger() on first use.
var Logger *log.Logger

// multiWriter wraps multiple writers and implements log.FdWriter
// by delegating Fd() to the first writer that supports it (typically os.Stdout).
type multiWriter struct {
	writers []io.Writer
}

func (m *multiWriter) Write(p []byte) (n int, err error) {
	for _, w := range m.writers {
		if _, err := w.Write(p); err != nil {
			return 0, err
		}
	}
	return len(p), nil
}

func (m *multiWriter) Fd() uintptr {
	for _, w := range m.writers {
		if fw, ok := w.(interface{ Fd() uintptr }); ok {
			return fw.Fd()
		}
	}
	return 0
}

// GetLogger returns a pre-initialized logger instance if available, else creates
// a new one and returns it after checking debug specifications.
func GetLogger() *log.Logger {
	if Logger != nil {
		return Logger
	}

	// Get config directory for log file
	configDir, err := getConfigDir()
	var logFile *os.File
	if err == nil {
		logPath := filepath.Join(configDir, "appman.log")
		logFile, _ = os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	}

	if logFile != nil {
		Logger = log.New(&multiWriter{writers: []io.Writer{os.Stdout, logFile}}).WithColor()
	} else {
		Logger = log.New(os.Stdout).WithColor()
	}
	if os.Getenv("APPMAN_DEBUG") == "1" {
		Logger = Logger.WithDebug()
	}

	return Logger
}

func getConfigDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "appman"), nil
}
