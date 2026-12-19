//go:build windows && withtray

package main

import _ "embed"

// Built first by the release: go build -ldflags "-H windowsgui" -o cmd/aurora/AuroraTray.exe ./cmd/aurora-tray
//
//go:embed AuroraTray.exe
var trayExe []byte
