package main

import (
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows/registry"
)

func init() {
	// Only refresh the existing per-user installer entry. Portable copies
	// must leave a separate installed version alone.
	if delivery != "direct" || os.Getenv("ZOCKRAD_RESTART_STAGE") == "" {
		return
	}
	exe, err := os.Executable()
	if err != nil {
		return
	}
	key, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Uninstall\Zockrad`, registry.QUERY_VALUE|registry.SET_VALUE)
	if err != nil {
		return
	}
	defer key.Close()
	path, _, err := key.GetStringValue("UninstallString")
	if err == nil && strings.EqualFold(strings.Trim(path, "\""), filepath.Join(filepath.Dir(exe), "Uninstall.exe")) {
		_ = key.SetStringValue("DisplayVersion", version)
	}
}
