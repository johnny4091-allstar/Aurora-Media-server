//go:build windows

package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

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
		s, err := m.CreateService(svcName, exe, mgr.Config{DisplayName: "Aurora Media Server", Description: "Self-hosted media server", StartType: mgr.StartAutomatic}, "-data", dataDir)
		if err != nil {
			return err
		}
		defer s.Close()
		// Restart on failure/exit-1 so self-updates take effect automatically.
		s.SetRecoveryActions([]mgr.RecoveryAction{{Type: mgr.ServiceRestart, Delay: 2 * time.Second}, {Type: mgr.ServiceRestart, Delay: 5 * time.Second}, {Type: mgr.ServiceRestart, Delay: 30 * time.Second}}, 86400)
		return s.Start()
	case "uninstall":
		s, err := m.OpenService(svcName)
		if err != nil {
			return err
		}
		defer s.Close()
		s.Control(svc.Stop)
		return s.Delete()
	case "start", "stop":
		s, err := m.OpenService(svcName)
		if err != nil {
			return err
		}
		defer s.Close()
		if cmd == "start" {
			return s.Start()
		}
		_, err = s.Control(svc.Stop)
		return err
	}
	return fmt.Errorf("unknown service command %q", cmd)
}
