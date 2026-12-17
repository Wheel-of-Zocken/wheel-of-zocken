//go:build linux || darwin

package main

import (
	"encoding/xml"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

func loginItem(enabled *bool) (bool, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return false, err
	}
	file := filepath.Join(home, "Library", "LaunchAgents", "org.zockrad.Zockrad.plist")
	if runtime.GOOS == "linux" {
		dir, e := os.UserConfigDir()
		if e != nil {
			return false, e
		}
		file = filepath.Join(dir, "autostart", "org.zockrad.Zockrad.desktop")
	}
	if enabled == nil {
		_, e := os.Stat(file)
		if os.IsNotExist(e) {
			return false, nil
		}
		return e == nil, e
	}
	if !*enabled {
		err = os.Remove(file)
		if os.IsNotExist(err) {
			err = nil
		}
		return false, err
	}
	exe, err := os.Executable()
	if err != nil {
		return false, err
	}
	if strings.ContainsAny(exe, "\r\n") {
		return false, errors.New("Invalid executable path")
	}
	var b strings.Builder
	if runtime.GOOS == "linux" {
		const system = "/run/current-system/sw/bin/zockrad"
		if p, e := filepath.EvalSymlinks(system); e == nil && (p == exe || filepath.Join(filepath.Dir(p), ".zockrad-wrapped") == exe) {
			exe = system
		}
		b.WriteString("[Desktop Entry]\nType=Application\nName=Zockrad\nExec=\"")
		b.WriteString(strings.NewReplacer("%", "%%", `\`, `\\\\`, `"`, `\\"`, "$", "\\\\$", "`", "\\\\`").Replace(exe))
		b.WriteString("\"\n")
	} else {
		b.WriteString(`<?xml version="1.0" encoding="UTF-8"?><plist version="1.0"><dict><key>Label</key><string>org.zockrad.Zockrad</string><key>ProgramArguments</key><array><string>`)
		_ = xml.EscapeText(&b, []byte(exe))
		b.WriteString("</string></array><key>RunAtLoad</key><true/></dict></plist>")
	}
	err = atomicFile(file, func(f *os.File) error { _, e := f.WriteString(b.String()); return e })
	return err == nil, err
}
