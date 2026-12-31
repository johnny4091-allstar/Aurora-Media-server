//go:build !windows

package main

import "os"

// protect keeps the data folder to this account; see protect_windows.go.
func protect(dir string, port int) { os.Chmod(dir, 0o700) }

// protectFolder does the same before anything in the folder is read.
func protectFolder(dir string) { os.Chmod(dir, 0o700) }
