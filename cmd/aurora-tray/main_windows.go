//go:build windows

// Command aurora-tray is the Windows notification-area icon for Aurora Media Server. The server
// itself runs as a Windows service with no window; this shows that it is there, opens it in the
// browser, and starts, stops or restarts it.
//
// Build with -ldflags "-H windowsgui" so that no console window appears.
package main

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"syscall"
	"time"

	"fyne.io/systray"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc/mgr"
)

//go:embed aurora.ico
var icon []byte

const svcName = "AuroraMediaServer"

// state is what the service is doing: running, stopped, busy (starting or stopping) or missing.
func state() string {
	m, err := windows.OpenSCManager(nil, nil, windows.SC_MANAGER_CONNECT)
	if err != nil {
		return "missing"
	}
	defer windows.CloseServiceHandle(m)
	s, err := windows.OpenService(m, windows.StringToUTF16Ptr(svcName), windows.SERVICE_QUERY_STATUS)
	if err != nil {
		return "missing"
	}
	defer windows.CloseServiceHandle(s)
	var st windows.SERVICE_STATUS
	if windows.QueryServiceStatus(s, &st) != nil {
		return "missing"
	}
	switch st.CurrentState {
	case windows.SERVICE_RUNNING:
		return "running"
	case windows.SERVICE_STOPPED:
		return "stopped"
	}
	return "busy"
}

// autoStart reports whether the service starts with Windows.
func autoStart() bool {
	m, err := windows.OpenSCManager(nil, nil, windows.SC_MANAGER_CONNECT)
	if err != nil {
		return true
	}
	defer windows.CloseServiceHandle(m)
	s, err := windows.OpenService(m, windows.StringToUTF16Ptr(svcName), windows.SERVICE_QUERY_CONFIG)
	if err != nil {
		return true
	}
	defer windows.CloseServiceHandle(s)
	c, err := (&mgr.Service{Name: svcName, Handle: s}).Config()
	return err != nil || c.StartType == mgr.StartAutomatic
}

// direct starts or stops the service with this user's own rights. The installer lets signed-in
// users do that; on a PC where it has not, this fails with "access denied".
func direct(cmd string) error {
	m, err := windows.OpenSCManager(nil, nil, windows.SC_MANAGER_CONNECT)
	if err != nil {
		return err
	}
	defer windows.CloseServiceHandle(m)
	access := uint32(windows.SERVICE_START)
	if cmd == "stop" {
		access = windows.SERVICE_STOP
	}
	s, err := windows.OpenService(m, windows.StringToUTF16Ptr(svcName), access)
	if err != nil {
		return err
	}
	defer windows.CloseServiceHandle(s)
	if cmd == "stop" {
		var st windows.SERVICE_STATUS
		err = windows.ControlService(s, windows.SERVICE_CONTROL_STOP, &st)
		if errors.Is(err, windows.ERROR_SERVICE_NOT_ACTIVE) {
			return nil
		}
		return err
	}
	err = windows.StartService(s, 0, nil)
	if errors.Is(err, windows.ERROR_SERVICE_ALREADY_RUNNING) {
		return nil
	}
	return err
}

func auroraExe() string {
	exe, _ := os.Executable()
	return filepath.Join(filepath.Dir(exe), "aurora.exe")
}

// elevated runs "aurora.exe -service <cmd>" as an administrator: Windows asks the person first.
func elevated(cmd string) error {
	return windows.ShellExecute(0, windows.StringToUTF16Ptr("runas"), windows.StringToUTF16Ptr(auroraExe()),
		windows.StringToUTF16Ptr("-service "+cmd), nil, windows.SW_HIDE)
}

func waitFor(want string, d time.Duration) bool {
	for end := time.Now().Add(d); time.Now().Before(end); time.Sleep(300 * time.Millisecond) {
		if state() == want {
			return true
		}
	}
	return state() == want
}

// do carries out start, stop or restart, and reports whether the server ended up as asked.
func do(cmd string) bool {
	step := func(c string) error {
		err := direct(c)
		if errors.Is(err, windows.ERROR_ACCESS_DENIED) {
			return elevated(c)
		}
		return err
	}
	switch cmd {
	case "start":
		return step("start") == nil && waitFor("running", 30*time.Second)
	case "stop":
		return step("stop") == nil && waitFor("stopped", 30*time.Second)
	case "restart":
		if state() != "stopped" {
			if step("stop") != nil || !waitFor("stopped", 30*time.Second) {
				return false
			}
		}
		return step("start") == nil && waitFor("running", 30*time.Second)
	}
	return false
}

// address is where the server answers on this PC.
func address() string {
	dir := os.Getenv("AURORA_DATA")
	if dir == "" {
		dir = filepath.Join(os.Getenv("ProgramData"), "Aurora")
	}
	c := struct {
		Port int `json:"port"`
	}{Port: 2026}
	// tray.json is the one file in Aurora's data folder that every account may read; servers
	// from before it existed left config.json readable instead.
	if b, err := os.ReadFile(filepath.Join(dir, "tray.json")); err == nil {
		json.Unmarshal(b, &c)
	} else if b, err := os.ReadFile(filepath.Join(dir, "config.json")); err == nil {
		json.Unmarshal(b, &c)
	}
	if c.Port == 0 {
		c.Port = 2026
	}
	return fmt.Sprintf("http://localhost:%d", c.Port)
}

func open(target string) {
	windows.ShellExecute(0, windows.StringToUTF16Ptr("open"), windows.StringToUTF16Ptr(target), nil, nil, windows.SW_SHOWNORMAL)
}

var label = map[string]string{"running": "Aurora is running", "stopped": "Aurora is stopped", "busy": "Aurora is starting or stopping…", "missing": "Aurora is not installed as a service"}

func main() {
	// For scripts and the installer's checks: AuroraTray.exe -do start|stop|restart|status
	if len(os.Args) == 3 && os.Args[1] == "-do" {
		if os.Args[2] == "status" {
			if state() == "running" {
				os.Exit(0)
			}
			os.Exit(3)
		}
		if !do(os.Args[2]) {
			os.Exit(1)
		}
		return
	}
	// A windowed program has nowhere to print: keep a small log for when something goes wrong.
	if f, err := os.Create(filepath.Join(os.TempDir(), "AuroraTray.log")); err == nil {
		windows.SetStdHandle(windows.STD_ERROR_HANDLE, windows.Handle(f.Fd()))
		os.Stderr = f
		log.SetOutput(f)
	}
	// One icon per signed-in person.
	if _, err := windows.CreateMutex(nil, false, windows.StringToUTF16Ptr("Local\\AuroraMediaServerTray")); errors.Is(err, syscall.ERROR_ALREADY_EXISTS) {
		return
	}
	systray.Run(ready, func() {})
}

func ready() {
	systray.SetIcon(icon)
	systray.SetTitle("Aurora")
	status := systray.AddMenuItem("Aurora Media Server", "")
	status.Disable()
	openItem := systray.AddMenuItem("Open Aurora", "Open Aurora in your web browser")
	systray.AddSeparator()
	startItem := systray.AddMenuItem("Start the server", "")
	stopItem := systray.AddMenuItem("Stop the server", "Stops Aurora until you start it again or restart this PC")
	restartItem := systray.AddMenuItem("Restart the server", "")
	systray.AddSeparator()
	autoItem := systray.AddMenuItemCheckbox("Start Aurora when Windows starts", "Windows asks for permission to change this", autoStart())
	systray.AddSeparator()
	quitItem := systray.AddMenuItem("Hide this icon", "Aurora keeps running. The icon comes back the next time you sign in.")
	systray.SetOnTapped(func() {
		if state() == "running" {
			open(address())
		}
	})

	working := false
	paint := func() {
		st := state()
		if working {
			st = "busy"
		}
		systray.SetTooltip(label[st])
		status.SetTitle(label[st])
		set := func(it *systray.MenuItem, on bool) {
			if on {
				it.Enable()
			} else {
				it.Disable()
			}
		}
		set(openItem, st == "running")
		set(startItem, st == "stopped")
		set(stopItem, st == "running")
		set(restartItem, st == "running")
		if autoStart() {
			autoItem.Check()
		} else {
			autoItem.Uncheck()
		}
	}
	paint()
	done := make(chan struct{}, 1)
	run := func(cmd string) {
		if working {
			return
		}
		working = true
		paint()
		go func() { do(cmd); done <- struct{}{} }()
	}
	go func() { // the menu is built; the library needs this function to return
		tick := time.NewTicker(3 * time.Second)
		for {
			select {
			case <-tick.C:
				paint()
			case <-done:
				working = false
				paint()
			case <-openItem.ClickedCh:
				open(address())
			case <-startItem.ClickedCh:
				run("start")
			case <-stopItem.ClickedCh:
				run("stop")
			case <-restartItem.ClickedCh:
				run("restart")
			case <-autoItem.ClickedCh:
				if autoStart() {
					elevated("manual")
				} else {
					elevated("auto")
				}
				time.AfterFunc(4*time.Second, func() { done <- struct{}{} })
			case <-quitItem.ClickedCh:
				systray.Quit()
				return
			}
		}
	}()
}
