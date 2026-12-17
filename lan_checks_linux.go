package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

func inspectFirewall(ctx context.Context, d *lanChecks, s overlayState) {
	udp := strconv.Itoa(s.Port)
	if _, err := os.Stat("/etc/NIXOS"); err == nil {
		d.System = "nixos"
		if commandOutput(ctx, "systemctl", "is-active", "firewall.service") != "active" {
			return
		}
		unit, _ := os.ReadFile("/etc/systemd/system/firewall.service")
		for _, line := range strings.Split(string(unit), "\n") {
			if !strings.HasPrefix(line, "ExecStart=@/nix/store/") {
				continue
			}
			// Read the active NixOS iptables ruleset without invoking its script.
			path := strings.Fields(strings.TrimPrefix(line, "ExecStart=@"))[0]
			if !strings.HasPrefix(filepath.Clean(path), "/nix/store/") || !strings.HasSuffix(path, "/bin/firewall-start") {
				continue
			}
			data, err := os.ReadFile(path)
			if err == nil {
				d.UDP, d.TCP = nixRules(string(data), udp, s.Device)
			}
			return
		}
		return
	}
	if bin, err := exec.LookPath("firewall-cmd"); err == nil && commandOutput(ctx, bin, "--state") == "running" {
		d.System = "firewalld"
		zone := func(device string) string {
			if device == "" {
				return ""
			}
			return commandOutput(ctx, bin, "--get-zone-of-interface="+device)
		}
		query := func(z, value string) string {
			if z == "" || strings.ContainsAny(z, " \n") {
				return ""
			}
			// --query-port exits with status 1 when no explicit rule exists.
			out, _ := exec.CommandContext(ctx, bin, "--zone="+z, "--query-port="+value).Output()
			switch strings.TrimSpace(string(out)) {
			case "yes":
				return "rule"
			case "no":
				return "missing"
			}
			return ""
		}
		fields := strings.Fields(commandOutput(ctx, "ip", "-4", "route", "show", "default"))
		for i, f := range fields {
			if f == "dev" && i+1 < len(fields) {
				d.UDP = query(zone(fields[i+1]), udp+"/udp")
				break
			}
		}
		d.TCP = query(zone(s.Device), port+"/tcp")
		return
	}
	if out := commandOutput(ctx, "ufw", "status"); strings.HasPrefix(out, "Status: active") {
		d.System = "ufw"
		for _, line := range strings.Split(out, "\n") {
			if !strings.Contains(line, "ALLOW") {
				continue
			}
			if strings.HasPrefix(line, udp+"/udp ") {
				d.UDP = "rule"
			}
			if strings.HasPrefix(line, port+"/tcp ") {
				d.TCP = "rule"
			}
		}
	}
}

// Only count global UDP rules and TCP rules that apply to this adapter.
// Unknown backends and custom chains are not proof of a blocked port.
func nixRules(script, udp, device string) (string, string) {
	if !strings.Contains(script, "ip46tables -A nixos-fw ") {
		return "", ""
	}
	var u, t bool
	for _, line := range strings.Split(script, "\n") {
		f := strings.Fields(line)
		if len(f) < 9 || strings.Join(f[:4], " ") != "ip46tables -A nixos-fw -p" || f[5] != "--dport" || f[7] != "-j" || f[8] != "nixos-fw-accept" {
			continue
		}
		bounds := strings.Split(f[6], ":")
		first, e := strconv.Atoi(bounds[0])
		last, err := strconv.Atoi(bounds[len(bounds)-1])
		if e != nil || err != nil {
			continue
		}
		matches := func(p string) bool { n, _ := strconv.Atoi(p); return first <= n && n <= last }
		if f[4] == "udp" && matches(udp) && len(f) == 9 {
			u = true
		}
		if f[4] == "tcp" && matches(port) && (len(f) == 9 || len(f) == 11 && f[9] == "-i" && (f[10] == device || strings.HasSuffix(f[10], "+") && strings.HasPrefix(device, strings.TrimSuffix(f[10], "+")))) {
			t = true
		}
	}
	return explicitRule(u), explicitRule(t)
}
