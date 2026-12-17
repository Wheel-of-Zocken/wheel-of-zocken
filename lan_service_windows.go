package main

import (
	"context"
	"errors"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"
	"os/exec"
	"path/filepath"
	"time"
)

const lanName = "ZockradLAN"

func serviceHome() string {
	folder, err := windows.KnownFolderPath(windows.FOLDERID_ProgramFiles, 0)
	if err != nil {
		panic(err)
	}
	return filepath.Join(folder, "ZockradLAN")
}
func elevateService(exe, action, owner string) error {
	cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-Command", `$p = Start-Process -FilePath $env:ZOCKRAD_APP -ArgumentList $env:ZOCKRAD_SERVICE -Verb RunAs -Wait -PassThru -ErrorAction Stop; exit $p.ExitCode`)
	cmd.Env = append(cmd.Environ(), "ZOCKRAD_APP="+exe, "ZOCKRAD_SERVICE="+action+" "+owner)
	return cmd.Run()
}
func registerLANService() error {
	m, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer m.Disconnect()
	s, err := m.CreateService(lanName, serviceFile("broker.exe"), mgr.Config{DisplayName: "Zockrad Virtual LAN", StartType: mgr.StartAutomatic}, "-lan-service")
	if err != nil {
		return err
	}
	defer s.Close()
	actions := []mgr.RecoveryAction{{Type: mgr.ServiceRestart, Delay: 3 * time.Second}, {Type: mgr.ServiceRestart, Delay: 15 * time.Second}, {Type: mgr.NoAction}}
	if err = s.SetRecoveryActions(actions, 300); err == nil {
		err = s.SetRecoveryActionsOnNonCrashFailures(true)
	}
	if err == nil {
		err = s.Start()
	}
	if err != nil {
		_ = s.Delete()
	}
	return err
}
func restartLANService() error    { return stopLANService(true) }
func unregisterLANService() error { return stopLANService(false) }
func stopLANService(restart bool) error {
	m, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer m.Disconnect()
	s, err := m.OpenService(lanName)
	if err != nil {
		return err
	}
	defer s.Close()
	_, _ = s.Control(svc.Stop)
	for range 60 {
		status, err := s.Query()
		if err != nil {
			return err
		}
		if status.State == svc.Stopped {
			if restart {
				return s.Start()
			}
			return s.Delete()
		}
		time.Sleep(100 * time.Millisecond)
	}
	return errors.New("Dienst läuft noch")
}

type lanHandler struct{}

func (lanHandler) Execute(_ []string, requests <-chan svc.ChangeRequest, status chan<- svc.Status) (bool, uint32) {
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	done := make(chan error, 1)
	go func() { done <- serveLAN(ctx) }()
	active := svc.Status{State: svc.Running, Accepts: svc.AcceptStop | svc.AcceptShutdown}
	status <- active
	for {
		select {
		case <-done:
			return false, 1
		case r := <-requests:
			if r.Cmd == svc.Stop || r.Cmd == svc.Shutdown {
				status <- svc.Status{State: svc.StopPending}
				stop()
				<-done
				return false, 0
			}
			status <- active
		}
	}
}
func runLANService() error { return svc.Run(lanName, lanHandler{}) }
