// Package logging provides a centralized logger instance for the appman application.
// By default logs go ONLY to ~/.config/appman/appman.log — not to the terminal.
// Set APPMAN_DEBUG=1 to also print debug logs to stderr.
package logging

import (
	"io"
	"os"
	"path/filepath"

	"github.com/withmandala/go-log"
)

// Logger is the global logger instance for the application.
var Logger *log.Logger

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

type discardFdWriter struct{}

func (discardFdWriter) Write(p []byte) (int, error) { return len(p), nil }
func (discardFdWriter) Fd() uintptr                 { return 0 }

// GetLogger returns the shared logger. Terminal is unused unless APPMAN_DEBUG=1.
func GetLogger() *log.Logger {
	if Logger != nil {
		return Logger
	}

	debug := os.Getenv("APPMAN_DEBUG") == "1"

	configDir, err := getConfigDir()
	var logFile *os.File
	if err == nil {
		_ = os.MkdirAll(configDir, 0o755)
		logPath := filepath.Join(configDir, "appman.log")
		logFile, _ = os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	}

	var writers []io.Writer
	if logFile != nil {
		writers = append(writers, logFile)
	}
	if debug {
		writers = append(writers, os.Stderr)
	}
	if len(writers) == 0 {
		Logger = log.New(discardFdWriter{})
	} else {
		Logger = log.New(&multiWriter{writers: writers}).WithColor()
	}

	if debug {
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
