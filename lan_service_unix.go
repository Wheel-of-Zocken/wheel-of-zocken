//go:build linux || darwin

package main

import (
	"context"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"syscall"
)

func serviceHome() string {
	if runtime.GOOS == "darwin" {
		return "/Library/PrivilegedHelperTools/org.zockrad.lan"
	}
	return "/var/lib/zockrad-lan"
}
func elevateService(exe, action, owner string) error {
	if runtime.GOOS == "darwin" {
		return exec.Command("/usr/bin/osascript", "-e", `on run argv
 do shell script (quoted form of item 1 of argv & " " & item 2 of argv & " " & quoted form of item 3 of argv) with administrator privileges
end run`, exe, action, owner).Run()
	}
	return exec.Command("pkexec", exe, action, owner).Run()
}
func runLANService() error {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer cancel()
	return serveLAN(ctx)
}

const unit = "/etc/systemd/system/zockrad-lan.service"
const plist = "/Library/LaunchDaemons/org.zockrad.lan.plist"

func nixService() bool {
	_, err := os.Stat("/etc/NIXOS")
	return err == nil
}
func registerLANService() error {
	if nixService() {
		return exec.Command("/run/current-system/sw/bin/systemctl", "start", "zockrad-lan.service").Run()
	}
	if runtime.GOOS == "darwin" {
		if err := os.WriteFile(plist, []byte(`<?xml version="1.0" encoding="UTF-8"?>
<plist version="1.0"><dict>
<key>Label</key><string>org.zockrad.lan</string>
<key>EnvironmentVariables</key><dict><key>HOME</key><string>/Library/PrivilegedHelperTools/org.zockrad.lan</string></dict>
<key>ProgramArguments</key><array><string>/Library/PrivilegedHelperTools/org.zockrad.lan/broker</string><string>-lan-service</string></array>
<key>KeepAlive</key><true/>
</dict></plist>`), 0644); err != nil {
			return err
		}
		return exec.Command("/bin/launchctl", "bootstrap", "system", plist).Run()
	}
	if err := os.WriteFile(unit, []byte(`[Unit]
Description=Zockrad virtual LAN
[Service]
ExecStart=/var/lib/zockrad-lan/broker -lan-service
Environment=HOME=/var/lib/zockrad-lan
Restart=on-failure
RestartSec=3
NoNewPrivileges=yes
ProtectHome=yes
PrivateTmp=yes
ProtectSystem=strict
ReadWritePaths=/var/lib/zockrad-lan
CapabilityBoundingSet=CAP_NET_ADMIN CAP_NET_RAW
[Install]
WantedBy=multi-user.target
`), 0644); err != nil {
		return err
	}
	if err := exec.Command("systemctl", "daemon-reload").Run(); err != nil {
		return err
	}
	return exec.Command("systemctl", "enable", "--now", "zockrad-lan.service").Run()
}
func restartLANService() error {
	if runtime.GOOS == "darwin" {
		return exec.Command("/bin/launchctl", "kickstart", "-k", "system/org.zockrad.lan").Run()
	}
	bin := "systemctl"
	if nixService() {
		bin = "/run/current-system/sw/bin/systemctl"
	}
	_ = exec.Command(bin, "reset-failed", "zockrad-lan.service").Run()
	return exec.Command(bin, "restart", "zockrad-lan.service").Run()
}
func unregisterLANService() error {
	if nixService() {
		return exec.Command("/run/current-system/sw/bin/systemctl", "stop", "zockrad-lan.service").Run()
	}
	if runtime.GOOS == "darwin" {
		_ = exec.Command("/bin/launchctl", "bootout", "system", plist).Run()
		return os.Remove(plist)
	}
	if err := exec.Command("systemctl", "disable", "--now", "zockrad-lan.service").Run(); err != nil {
		return err
	}
	if err := os.Remove(unit); err != nil {
		return err
	}
	return exec.Command("systemctl", "daemon-reload").Run()
}
