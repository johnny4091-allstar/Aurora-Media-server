//go:build !windows

package main

import "os"

// protect keeps the data folder to this account; see protect_windows.go.
func protect(dir string, port int) { os.Chmod(dir, 0o700) }
