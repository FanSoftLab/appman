// Package daemon provides systemd integration for the appmand background service.
// It includes utilities to install, enable, and manage the systemd user service.
package daemon

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path"
	"strings"
	"time"

	"github.com/adrg/xdg"
)

// quoteUnitPath quotes a program path for ExecStart, where "%" and "$" are special.
func quoteUnitPath(p string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`, `%`, `%%`, `$`, `$$`).Replace(p) + `"`
}

// installSystemdService creates and installs the systemd user service file for appmand.
// https://github.com/probonopd/go-appimage/blob/23ad67c727fb762867fe96db06d600a7cdaf297d/src/appimaged/prerequisites.go#L463
func installSystemdService() error {
	var err error

	var pathToServiceDir string

	self, err := os.Executable()
	if err != nil {
		return fmt.Errorf("get executable: %w", err)
	}

	home, _ := os.UserHomeDir()
	// Note that https://www.freedesktop.org/software/systemd/man/systemd.unit.html
	// says $XDG_CONFIG_HOME/systemd/user or $HOME/.config/systemd/user
	// Units of packages that have been installed in the home directory
	// ($XDG_CONFIG_HOME is used if set, ~/.config otherwise)

	if os.Getenv("XDG_CONFIG_HOME") != "" {
		log.Println("Creating $XDG_CONFIG_HOME/systemd/user/appmand.service")

		err = os.MkdirAll(xdg.ConfigHome+"/systemd/user/", 0o750)
		if err != nil {
			return fmt.Errorf("mkdir: %w", err)
		}

		pathToServiceDir = xdg.ConfigHome + "/systemd/user/"
	} else {
		log.Println("Creating ~/.config/systemd/user/appmand.service")

		err = os.MkdirAll(home+"/.config/systemd/user/", 0o750)
		if err != nil {
			return fmt.Errorf("mkdir: %w", err)
		}

		pathToServiceDir = home + "/.config/systemd/user/"
	}

	logger.Debugf("Found the self path to be at %s", self)
	systemdService := []byte(`[Unit]
Description=Appman Updater daemon
After=network.target
[Service]
Type=simple
ExecStart=` + quoteUnitPath(self) + ` daemon
LimitNOFILE=65536
RestartSec=3
Restart=always
StandardOutput=journal
StandardError=journal
SyslogIdentifier=appmand
Environment=LAUNCHED_BY_SYSTEMD=1
[Install]
WantedBy=default.target`)

	logger.Debugf("Writing appmand.service to %s", pathToServiceDir)

	err = os.WriteFile(path.Join(pathToServiceDir, "appmand.service"), systemdService, 0o600)
	if err != nil {
		return fmt.Errorf("write service file: %w", err)
	}

	_, err = systemctl("daemon-reload")
	if err != nil {
		return fmt.Errorf("systemctl daemon-reload failed: %w", err)
	}

	return nil
}

// SetupToRunThroughSystemd checks if this process has been launched through
// systemd on a systemd system and takes appropriate measures if it has not,
// either because systemd was not yet set up to launch it, or because
// another (newer?) version has been launched manually by the user outside
// of systemd.
// https://github.com/probonopd/go-appimage/blob/23ad67c727fb762867fe96db06d600a7cdaf297d/src/appimaged/prerequisites.go#L322
func SetupToRunThroughSystemd() error {
	if !CheckIfRunningSystemd() {
		logger.Warn("This system is not running systemd")
		logger.Warn("This is not a problem; skipping checking the systemd service")

		return nil
	}

	if CheckIfInvokedBySystemd() {
		return nil
	}

	logger.Debugf("Manually launched, not by systemd. Check if enabled in systemd...")

	if err := ensureServiceInstalled(); err != nil {
		return err
	}

	statusOutput, err := getServiceStatus()
	if err != nil {
		logger.Debug(statusOutput)
		logger.Debug(err)
	}

	output := strings.TrimSpace(string(statusOutput))

	if strings.Contains(output, " enabled; ") {
		return restartService()
	}

	return enableAndStartService()
}

func ensureServiceInstalled() error {
	if _, err := os.Stat("/etc/systemd/user/appmand.service"); os.IsNotExist(err) {
		log.Println("/etc/systemd/user/appmand.service does not exist")
		if err := installSystemdService(); err != nil {
			return fmt.Errorf("install systemd service: %w", err)
		}
	}

	return nil
}

// systemctl runs a command of the user service manager and returns its output.
func systemctl(args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	return exec.CommandContext(ctx, "systemctl", append([]string{"--user"}, args...)...).CombinedOutput() //nolint:gosec // G204: the arguments are constants
}

func getServiceStatus() ([]byte, error) {
	output, err := systemctl("status", "appmand")
	if err != nil {
		return output, fmt.Errorf("get service status: %w", err)
	}
	return output, nil
}

func restartService() error {
	logger.Infof("Restarting via systemd...")

	_, err := systemctl("restart", "appmand")
	if err != nil {
		return fmt.Errorf("systemctl restart failed: %w", err)
	}

	return nil
}

func enableAndStartService() error {
	logger.Infof("Enabling systemd service...")

	_, err := systemctl("enable", "appmand")
	if err != nil {
		return fmt.Errorf("systemctl enable failed: %w", err)
	}

	logger.Infof("Starting systemd service...")

	_, err = systemctl("restart", "appmand")
	if err != nil {
		return fmt.Errorf("systemctl restart failed: %w", err)
	}

	logger.Infof("Exiting...")

	return nil
}
