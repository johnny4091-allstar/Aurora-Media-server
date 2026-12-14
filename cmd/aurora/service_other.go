//go:build !windows

package main

import "errors"

func runAsService(string) bool { return false }

func serviceControl(string, string) error {
	return errors.New("service management is only available on Windows")
}
