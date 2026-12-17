//go:build windows

package main

import (
	"bytes"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows/registry"
)

// The tray icon is its own small program, AuroraTray.exe, because a Windows service cannot show
// anything on the desktop. Release builds carry it inside aurora.exe (see tray_embed_windows.go)
// and put it in place here, so a server that updates itself gets the icon too.

const trayRunKey = `Software\Microsoft\Windows\CurrentVersion\Run`

func trayPath() string {
	exe, _ := os.Executable()
	return filepath.Join(filepath.Dir(exe), "AuroraTray.exe")
}

// setupTray writes AuroraTray.exe next to aurora.exe, makes it start when someone signs in, and
// lets signed-in people start and stop the server from it. Needs administrator or service rights.
func setupTray() {
	allowUserControl()
	if len(trayExe) == 0 {
		return
	}
	p := trayPath()
	if old, err := os.ReadFile(p); err != nil || !bytes.Equal(old, trayExe) {
		// A running icon keeps its file open: Windows still lets it be renamed out of the way.
		os.Remove(p + ".old")
		os.Rename(p, p+".old")
		if err := os.WriteFile(p, trayExe, 0o755); err != nil {
			os.Rename(p+".old", p)
			log.Print("tray icon: ", err)
			return
		}
		os.Remove(p + ".old")
	}
	k, _, err := registry.CreateKey(registry.LOCAL_MACHINE, trayRunKey, registry.SET_VALUE)
	if err != nil {
		log.Print("tray icon: ", err)
		return
	}
	defer k.Close()
	k.SetStringValue("AuroraTray", `"`+p+`"`)
}

func removeTray() {
	exec.Command("taskkill", "/F", "/IM", "AuroraTray.exe").Run()
	if k, err := registry.OpenKey(registry.LOCAL_MACHINE, trayRunKey, registry.SET_VALUE); err == nil {
		k.DeleteValue("AuroraTray")
		k.Close()
	}
	os.Remove(trayPath())
	os.Remove(trayPath() + ".old")
}

// userACE lets people signed in at this PC start, stop and look at the service (and nothing else:
// they cannot change what it runs).
// Written the way Windows reports it back, so that it is added only once.
const userACE = "(A;;LCRPWPRC;;;IU)"

func allowUserControl() {
	out, err := exec.Command("sc.exe", "sdshow", svcName).Output()
	sd := strings.TrimSpace(string(out))
	if err != nil || !strings.HasPrefix(sd, "D:") || strings.Contains(sd, userACE) {
		return
	}
	if i := strings.Index(sd, "S:"); i > 0 {
		sd = sd[:i] + userACE + sd[i:]
	} else {
		sd += userACE
	}
	if err := exec.Command("sc.exe", "sdset", svcName, sd).Run(); err != nil {
		log.Print("tray icon: could not let users control the service: ", err)
	}
}
