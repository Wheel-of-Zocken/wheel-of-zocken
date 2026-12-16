package main

import (
	"fmt"
	"net/url"
	"slices"
	"strings"
)

type Minimum struct {
	Vulkan                  bool `json:",omitempty"`
	RAMMiB, CPUMHz, VRAMMiB int64
	CPUModels, GPUModels    []string
	CPUAny, GPUAny          bool
	Arch, GPUReview         string
}
type Check struct{ Label, State, Detail string }
type Compatibility struct {
	State  string
	Checks []Check
}

const (
	pass    = "pass"
	fail    = "fail"
	unknown = "unknown"
)

func (m Minimum) validate() error {
	if m.RAMMiB < 0 || m.CPUMHz < 0 || m.VRAMMiB < 0 || m.CPUAny && (m.CPUMHz > 0 || len(m.CPUModels) > 0) || m.GPUAny && (m.Vulkan || m.VRAMMiB > 0 || len(m.GPUModels) > 0 || m.GPUReview != "") {
		return fmt.Errorf("Widersprüchliche Mindestanforderungen")
	}
	for _, list := range [][]string{m.CPUModels, m.GPUModels} {
		for _, model := range list {
			if strings.TrimSpace(model) == "" {
				return fmt.Errorf("Leeres Hardwaremodell")
			}
		}
	}
	return nil
}
func validSource(s string) bool {
	u, e := url.Parse(s)
	return s == "" || (e == nil && u.Scheme == "https" && u.Hostname() != "" && u.User == nil)
}
func threshold(actual, min int64) string {
	if actual <= 0 {
		return unknown
	}
	if actual < min {
		return fail
	}
	return pass
}
func modelMatch(name string, models []string) bool {
	return slices.ContainsFunc(models, func(model string) bool { return strings.EqualFold(strings.TrimSpace(name), strings.TrimSpace(model)) })
}
func combine(a, b string) string {
	if a == fail || b == fail {
		return fail
	}
	if a == unknown || b == unknown {
		return unknown
	}
	return pass
}
func assess(card Card, h Hardware) Compatibility {
	r := Compatibility{State: pass}
	add := func(label, state, detail string) {
		r.Checks = append(r.Checks, Check{label, state, detail})
		r.State = combine(r.State, state)
	}
	if card.Available == nil {
		add("Paket", unknown, "Plattform unbekannt")
	} else if !*card.Available {
		add("Paket", fail, "Kein Paket für dieses Betriebssystem")
	}
	m := card.Minimum
	if m == nil {
		add("Hardware", unknown, "Kein automatischer Vergleich möglich. Bitte die Angaben oben mit deinem PC vergleichen.")
		return r
	}
	if m.Arch != "" {
		s := pass
		if m.Arch != h.Arch {
			s = fail
		}
		add("Architektur", s, m.Arch)
	}
	if m.CPUMHz > 0 {
		add("CPU-Takt", threshold(h.MHz, m.CPUMHz), fmt.Sprintf("Mindestens %d MHz", m.CPUMHz))
	}
	if len(m.CPUModels) > 0 {
		s := unknown
		if modelMatch(h.CPU, m.CPUModels) {
			s = pass
		}
		add("CPU-Modell", s, strings.Join(m.CPUModels, " / "))
	}
	if m.CPUAny {
		add("CPU", pass, "Kein bestimmtes Modell erforderlich")
	} else if m.CPUMHz == 0 && len(m.CPUModels) == 0 {
		add("CPU", unknown, "Kein Minimum angegeben")
	}
	if m.RAMMiB > 0 {
		s := threshold(h.RAMMiB, m.RAMMiB)
		if s == fail && h.RAMLowerBound {
			s = unknown
		}
		add("RAM", s, fmt.Sprintf("Mindestens %d MiB", m.RAMMiB))
	} else {
		add("RAM", unknown, "Kein Minimum angegeben")
	}
	if m.GPUAny {
		add("GPU", pass, "Integrierte Grafik genügt")
	} else if len(m.GPUModels) > 0 || m.VRAMMiB > 0 {
		// A single adapter must satisfy both conditions. Unlisted models may be faster.
		state := fail
		if len(h.GPUs) == 0 {
			state = unknown
		}
		for _, gpu := range h.GPUs {
			s := pass
			if len(m.GPUModels) > 0 && !modelMatch(gpu.Name, m.GPUModels) {
				s = unknown
			}
			if m.VRAMMiB > 0 {
				s = combine(s, threshold(gpu.VRAMMiB, m.VRAMMiB))
			}
			if s == pass {
				state = pass
				break
			}
			if s == unknown {
				state = unknown
			}
		}
		detail := strings.Join(m.GPUModels, " / ")
		if m.VRAMMiB > 0 {
			detail = strings.TrimSpace(fmt.Sprintf("%s · %d MiB VRAM", detail, m.VRAMMiB))
			detail = strings.TrimPrefix(detail, "· ")
		}
		add("GPU", state, detail)
	} else if m.GPUReview == "" && !m.Vulkan {
		add("GPU", unknown, "Kein Minimum angegeben")
	}
	if m.Vulkan {
		if h.VulkanGPU == "" {
			add("Vulkan", unknown, "Kein Hardwaretreiber erkannt. Grafiktreiber prüfen.")
		} else {
			state := unknown
			var major, minor int
			if n, _ := fmt.Sscanf(h.VulkanVersion, "%d.%d", &major, &minor); n == 2 && (major > 1 || major == 1 && minor >= 4) {
				state = pass
			}
			add("Vulkan", state, h.VulkanVersion+" · "+h.VulkanGPU+" · Ziel für Proton: 1.4")
		}
	}
	if m.GPUReview != "" {
		add("Grafik", unknown, m.GPUReview)
	}
	return r
}

// These are the Windows game minima published by Valve, not a guarantee
// that the compatibility runtime will work. The preset ships the same x64
// game on all systems. x86-64 includes SSE. Apple Silicon uses Rosetta.
func (g *Game) propRequirements() {
	if g.Mods == nil || g.Packages["windows"].Entry != "cstrike_win64.exe" {
		return
	}
	if g.SourceURL == "" {
		g.SourceURL = "https://store.steampowered.com/app/240/CounterStrike_Source/"
	}
	if g.Minimum == nil {
		g.Minimum = make(map[string]Minimum)
	}
	for platform, extra := range map[string]string{
		"windows": "",
		"linux":   "",
		"darwin":  " · Kompatibilität mit Wine prüfen, auf Apple Silicon auch Rosetta",
	} {
		if prior, custom := g.Minimum[platform]; custom {
			if platform == "linux" && prior.GPUReview == "Grafikkarte ab DirectX 8.1 (Windows-Spiel) · Für Proton zusätzlich Vulkan-Treiber prüfen" {
				prior.GPUReview = ""
				prior.Vulkan = true
				g.Minimum[platform] = prior
			}
			continue
		}
		if _, exists := g.Packages[platform]; !exists {
			continue
		}
		m := Minimum{CPUMHz: 1700, RAMMiB: 512, GPUReview: "Grafikkarte ab DirectX 8.1 (Windows-Spiel)" + extra}
		if platform == "linux" {
			m.Vulkan = true
			m.GPUReview = ""
		}
		if platform != "darwin" {
			m.Arch = "amd64"
		}
		g.Minimum[platform] = m
	}
}
