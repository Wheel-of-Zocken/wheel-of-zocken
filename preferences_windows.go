package main

import (
	"context"
	"golang.org/x/sys/windows/registry"
	"os"
	"os/exec"
	"strings"
	"syscall"
)

func loginItem(enabled *bool) (bool, error) {
	k, e := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Run`, registry.QUERY_VALUE|registry.SET_VALUE)
	if e != nil {
		return false, e
	}
	defer k.Close()
	if enabled == nil {
		_, _, e = k.GetStringValue(windowTitle)
		if e == registry.ErrNotExist {
			return false, nil
		}
		return e == nil, e
	}
	if !*enabled {
		e = k.DeleteValue(windowTitle)
		if e == registry.ErrNotExist {
			e = nil
		}
		return false, e
	}
	exe, e := os.Executable()
	if e == nil {
		e = k.SetStringValue(windowTitle, `"`+exe+`"`)
	}
	return e == nil, e
}
func shellDialog(ctx context.Context, script string) (string, error) {
	cmd := exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-STA", "-Command", "[Console]::OutputEncoding=[Text.UTF8Encoding]::new(); Add-Type -AssemblyName System.Windows.Forms; "+script)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	b, e := cmd.Output()
	return strings.TrimRight(string(b), "\r\n"), e
}
func pickPath(ctx context.Context, folder bool) (string, error) {
	kind, prop := "OpenFileDialog", "FileName"
	if folder {
		kind, prop = "FolderBrowserDialog", "SelectedPath"
	}
	return shellDialog(ctx, "$d=New-Object Windows.Forms."+kind+"; if($d.ShowDialog() -eq 'OK'){$d."+prop+"}")
}
func notifyDesktop(ctx context.Context, title string) error {
	_, e := shellDialog(ctx, `$i=New-Object Windows.Forms.NotifyIcon; $i.Icon=[Drawing.SystemIcons]::Information; $i.Visible=$true; $i.ShowBalloonTip(3000,'Zockrad','`+title+`','Info'); Start-Sleep 4; $i.Dispose()`)
	return e
}
