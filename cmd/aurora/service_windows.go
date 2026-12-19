//go:build windows

package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"syscall"
	"time"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"
)

const svcName = "AuroraMediaServer"

type handler struct{ dataDir string }

func (h *handler) Execute(_ []string, req <-chan svc.ChangeRequest, st chan<- svc.Status) (bool, uint32) {
	st <- svc.Status{State: svc.StartPending}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- run(ctx, h.dataDir, restartSelf) }()
	st <- svc.Status{State: svc.Running, Accepts: svc.AcceptStop | svc.AcceptShutdown}
	for {
		select {
		case c := <-req:
			switch c.Cmd {
			case svc.Interrogate:
				st <- c.CurrentStatus
			case svc.Stop, svc.Shutdown:
				st <- svc.Status{State: svc.StopPending}
				cancel()
				<-done
				return false, 0
			}
		case err := <-done:
			cancel()
			if err != nil {
				log.Printf("server stopped: %v", err)
				return false, 1
			}
			return false, 0
		}
	}
}

func runAsService(dataDir string) bool {
	if ok, err := svc.IsWindowsService(); err != nil || !ok {
		return false
	}
	isService = true
	go setupTray() // also reaches servers that updated themselves
	if err := svc.Run(svcName, &handler{dataDir}); err != nil {
		log.Fatal(err)
	}
	return true
}

func serviceControl(cmd, dataDir string) error {
	m, err := mgr.Connect()
	if err != nil {
		return fmt.Errorf("must run from an elevated (Administrator) prompt: %w", err)
	}
	defer m.Disconnect()
	switch cmd {
	case "install":
		exe, _ := os.Executable()
		// Reinstalling over an existing install: keep the service, point it at this exe, start it.
		s, err := m.OpenService(svcName)
		if err == nil {
			if c, cerr := s.Config(); cerr == nil {
				c.BinaryPathName = syscall.EscapeArg(exe) + " -data " + syscall.EscapeArg(dataDir)
				s.UpdateConfig(c)
			}
		} else {
			s, err = m.CreateService(svcName, exe, mgr.Config{DisplayName: "Aurora Media Server", Description: "Self-hosted media server", StartType: mgr.StartAutomatic}, "-data", dataDir)
			if err != nil {
				return err
			}
		}
		defer s.Close()
		// Restart on failure/exit-1 so self-updates take effect automatically.
		s.SetRecoveryActions([]mgr.RecoveryAction{{Type: mgr.ServiceRestart, Delay: 2 * time.Second}, {Type: mgr.ServiceRestart, Delay: 5 * time.Second}, {Type: mgr.ServiceRestart, Delay: 30 * time.Second}}, 86400)
		setupTray()
		if err := s.Start(); err != nil && !errors.Is(err, windows.ERROR_SERVICE_ALREADY_RUNNING) {
			return err
		}
		return nil
	case "uninstall":
		removeTray()
		s, err := m.OpenService(svcName)
		if err != nil {
			return err
		}
		defer s.Close()
		s.Control(svc.Stop)
		return s.Delete()
	case "start", "stop", "restart", "auto", "manual":
		s, err := m.OpenService(svcName)
		if err != nil {
			return err
		}
		defer s.Close()
		if cmd == "auto" || cmd == "manual" { // whether the server starts with Windows
			c, err := s.Config()
			if err != nil {
				return err
			}
			c.StartType = mgr.StartAutomatic
			if cmd == "manual" {
				c.StartType = mgr.StartManual
			}
			return s.UpdateConfig(c)
		}
		if cmd != "start" {
			if _, err := s.Control(svc.Stop); err != nil && !errors.Is(err, windows.ERROR_SERVICE_NOT_ACTIVE) {
				return err
			}
			if cmd == "stop" {
				return nil
			}
			for i := 0; i < 100; i++ { // restart: wait for it to finish stopping
				if st, err := s.Query(); err != nil || st.State == svc.Stopped {
					break
				}
				time.Sleep(300 * time.Millisecond)
			}
		}
		if err := s.Start(); err != nil && !errors.Is(err, windows.ERROR_SERVICE_ALREADY_RUNNING) {
			return err
		}
		return nil
	}
	return fmt.Errorf("unknown service command %q", cmd)
}
