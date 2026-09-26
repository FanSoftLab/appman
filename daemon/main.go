// Package daemon implements the appmand background service for automatic AppImage updates.
// It runs as a systemd user service and periodically checks for updates to installed AppImages,
// downloading and applying them in the background. It uses exponential backoff for network
// connectivity checks and sends desktop notifications when updates are applied.
package daemon

import (
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"appman/internal/helpers"
	"appman/logging"
	"github.com/gen2brain/beeep"
)

var logger = logging.GetLogger()

// UpdateFunction is a function type that performs an update check and returns
// a slice of updated app executable names and any error encountered.
type UpdateFunction func() ([]string, error)

func upgrade(c chan int, s chan os.Signal, updater UpdateFunction) {
	defer func() {
		if r := recover(); r != nil {
			logger.Errorf("upgrade goroutine recovered from panic: %v", r)
		}
	}()

	for {
		select {
		case <-c:
			apps, err := updater()
			if err != nil {
				logger.Warnf("updater failed: %v", err)
				continue
			}
			if len(apps) > 0 {
				logger.Infof("Apps have been updated, %s", apps)

				err := beeep.Notify("Appman ⚡️",
					"Updated "+strings.Join(apps, ", "), "")
				if err != nil {
					logger.Warnf("notification failed: %v", err)
				}
			} else {
				logger.Infof("All apps up-to-date")
			}

		case <-s:
			fmt.Println("quit")
			return
		}
	}
}

// Sync starts the appmand daemon synchronization loop.
// It runs a background goroutine that:
//  1. Waits for internet connectivity (with exponential backoff)
//  2. Calls the provided updater function every hour
//  3. Sends desktop notifications for any updated apps
//  4. Handles SIGINT and SIGTERM for graceful shutdown
//
// The updater function is typically appimage.Upgrade, which checks all installed AppImages.
//
// Parameters:
//   - updater: A function that performs the update check and returns updated app names.
//
// This function blocks until a termination signal is received.
func Sync(updater UpdateFunction) {
	s := make(chan os.Signal, 1)
	signal.Notify(s, os.Interrupt)
	signal.Notify(s, syscall.SIGTERM)

	c := make(chan int)
	count := 0

	go func() {
		defer func() {
			if r := recover(); r != nil {
				logger.Errorf("sync goroutine recovered from panic: %v", r)
			}
		}()
		for {
			waitUntilOnline()
			logger.Infof("appmand: Checking for updates [%d]", count)

			count++
			c <- count

			time.Sleep(time.Hour)
		}
	}()
	upgrade(c, s, updater)
}

func waitUntilOnline() {
	// wait for internet connection
	isOnline := helpers.CheckIfOnline()
	heartbeat := 1

	for !isOnline {
		time.Sleep(time.Second * time.Duration(heartbeat))

		if heartbeat < 300 {
			heartbeat *= 2
		}

		logger.Infof("Not connected to internet, retrying in %d seconds", heartbeat)

		isOnline = helpers.CheckIfOnline()
	}
}
