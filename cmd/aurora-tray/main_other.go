//go:build !windows

// Command aurora-tray is the Windows notification-area icon for Aurora Media Server.
package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintln(os.Stderr, "the Aurora tray icon is only for Windows")
	os.Exit(1)
}
