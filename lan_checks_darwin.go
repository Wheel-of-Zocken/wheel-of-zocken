package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
)

func inspectFirewall(ctx context.Context, d *lanChecks, s overlayState) {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	check := func(path string) string {
		out := strings.ToLower(commandOutput(ctx, "/usr/libexec/ApplicationFirewall/socketfilterfw", "--getappblocked", path))
		if strings.Contains(out, "not blocked") || strings.Contains(out, "allowed") {
			return "rule"
		}
		if strings.Contains(out, "is blocked") {
			return "blocked"
		}
		return ""
	}
	d.UDP = check(filepath.Join(filepath.Dir(exe), "zockrad-lan"))
	d.TCP = check(exe)
}
