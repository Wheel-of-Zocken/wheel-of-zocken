package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestCompatibility(t *testing.T) {
	yes, no := true, false
	rig := Hardware{CPU: "CPU A", Arch: "amd64", MHz: 3000, RAMMiB: 8192, GPUs: []GPU{{"GPU A", 4096}, {"GPU B", 8192}}}
	for _, tc := range []struct {
		name string
		min  *Minimum
		ok   *bool
		want string
	}{
		{"matched", &Minimum{RAMMiB: 8192, CPUMHz: 1400, GPUModels: []string{"GPU B"}, VRAMMiB: 8192}, &yes, pass},
		{"unlisted CPU", &Minimum{RAMMiB: 1024, CPUModels: []string{"CPU Z"}, GPUAny: true}, &yes, unknown},
		{"unlisted GPU", &Minimum{RAMMiB: 512, CPUAny: true, GPUModels: []string{"GPU X"}}, &yes, unknown},
		{"different adapters cannot combine", &Minimum{RAMMiB: 512, CPUAny: true, GPUModels: []string{"GPU A"}, VRAMMiB: 8192}, &yes, unknown},
		{"insufficient VRAM", &Minimum{RAMMiB: 512, CPUAny: true, VRAMMiB: 12288}, &yes, fail},
		{"unpublished graphics", &Minimum{RAMMiB: 512, CPUMHz: 1400, GPUReview: "OpenGL prüfen"}, &yes, unknown},
		{"insufficient RAM", &Minimum{RAMMiB: 16384, CPUAny: true, GPUAny: true}, &yes, fail},
		{"wrong platform", nil, &no, fail}, {"legacy", nil, nil, unknown},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := assess(Card{Available: tc.ok, Minimum: tc.min}, rig)
			if r.State != tc.want {
				t.Fatal(r)
			}
		})
	}
}
func TestSealedRequirements(t *testing.T) {
	h, e := preparedHost(t.TempDir(), t.TempDir())
	must(t, e)
	g := &h.E.Games[0]
	g.Minimum = map[string]Minimum{"web": {RAMMiB: 4096}}
	g.SourceURL = "https://example.com/secret-title"
	b, _ := json.Marshal(h.view("windows", false))
	if strings.Contains(string(b), "secret-title") || !strings.Contains(string(b), "RAMMiB") {
		t.Fatal(string(b))
	}
	h.E.Seen[g.Alias] = true
	if h.view("windows", false).Games[0].SourceURL != g.SourceURL {
		t.Fatal("missing source after reveal")
	}
}
func TestNativeHardwareProbe(t *testing.T) {
	h := detectHardware()
	if h.RAMMiB == 0 && h.CPU == "" {
		t.Fatal("Neither memory nor CPU could be identified")
	}
}
