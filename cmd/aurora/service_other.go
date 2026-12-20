//go:build !windows

package main

import (
	"errors"
	"os"
)

// runAsService notes whether a supervisor keeps the program running: systemd (which sets
// INVOCATION_ID for a service) or a container. Restarting is then a matter of exiting, and the
// supervisor starts the program again. It never runs the program itself, so it returns false.
func runAsService(string) bool {
	isService = os.Getenv("INVOCATION_ID") != "" || os.Getenv("AURORA_DOCKER") != ""
	return false
}

func serviceControl(string, string) error {
	return errors.New("on Linux, Aurora runs as a systemd service: use systemctl (the install script sets it up)")
}
