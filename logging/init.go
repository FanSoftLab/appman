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
	"os"

	"github.com/withmandala/go-log"
)

// Logger is the global logger instance for the application.
// Initialized by GetLogger() on first use.
var Logger *log.Logger

// GetLogger returns a pre-initialized logger instance if available, else creates
// a new one and returns it after checking debug specifications.
func GetLogger() *log.Logger {
	if Logger != nil {
		return Logger
	}

	Logger = log.New(os.Stdout).WithColor()
	if os.Getenv("APPMAN_DEBUG") == "1" {
		Logger = Logger.WithDebug()
	}

	return Logger
}
