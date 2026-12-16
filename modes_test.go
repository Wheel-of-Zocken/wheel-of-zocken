package main

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestSharedModeDownloads(t *testing.T) {
	dir, store := t.TempDir(), t.TempDir()
	must(t, os.Mkdir(filepath.Join(dir, "base"), 0700))
	must(t, os.WriteFile(filepath.Join(dir, "base", "cstrike_win64.exe"), []byte("fixture"), 0700))
	must(t, os.WriteFile(filepath.Join(dir, "cover.png"), []byte("\x89PNG\r\n\x1a\n"), 0600))
	recipe := Recipe{Alias: "one", Name: "First", Rules: "Play", Requirements: "x64", Common: "base", Cover: "cover.png", Teams: 2, MinPerTeam: 1, MaxPerTeam: 5, Platforms: map[string]Source{"windows": {Entry: "cstrike_win64.exe"}}}
	second := recipe
	second.Alias = "two"
	second.Common = "./base"
	games, err := compileRecipes([]Recipe{recipe, second}, dir, store)
	must(t, err)
	files, err := os.ReadDir(store)
	must(t, err)
	if len(files) != 1 {
		t.Fatal("base packaged twice")
	}
	a, b := games[0].Packages["windows"], games[1].Packages["windows"]
	if !bytes.Equal(a.Shared.Key, b.Shared.Key) || a.Mode == b.Mode {
		t.Fatal("expected shared encryption and distinct modes")
	}
	h, err := loadHost(dir, store)
	must(t, err)
	games[0].Mods = &Package{Key: randomBytes(32), Chunks: []string{hash([]byte("plugin"))}}
	h.catalog = games[:1]
	h.E.Games = h.catalog
	before, ids, err := snapshotPlan(h, "windows")
	must(t, err)
	must(t, h.teamCompetition("one", "competition"))
	if h.teamCompetition("one", "competition") == nil || len(h.E.Games) != 1 {
		t.Fatal("duplicate alias or silently scheduled game")
	}
	must(t, h.selectGame("competition", true))
	after, added, err := snapshotPlan(h, "windows")
	must(t, err)
	if !slices.Equal(ids, added) || before.ID != after.ID || len(ids) != 2 {
		t.Fatal("extra downloads for second mode")
	}
	h.E.Seen = map[string]bool{"competition": true}
	v := h.view("windows", true)
	if v.Games[0].Mods != nil || v.Games[0].Name != "" || v.Games[0].Packages["local"].Mode != "" || v.Games[1].Mods != nil {
		t.Fatal("unrevealed mode or server leaked")
	}
	h.E.Seen["one"] = true
	if h.view("windows", false).Games[0].Mods != nil {
		t.Fatal("spectator got server key")
	}
	c := &Client{internet: &preshare{}, cache: t.TempDir()}
	must(t, c.loadLibrary())
	for _, g := range h.view("windows", true).Games {
		must(t, c.remember(h.E.ID, g, g.Packages["local"]))
	}
	offline := &Client{internet: &preshare{}, cache: c.cache}
	must(t, offline.loadLibrary())
	if len(offline.library.Items) != 2 {
		t.Fatal("library entries collided")
	}
	for _, g := range offline.library.Items {
		if (g.Mods != nil) != (g.Alias == "one") {
			t.Fatal("wrong offline server profile")
		}
	}
	app := &App{client: offline}
	if app.freeAction(freeRequest{Op: "play", Alias: "one"}) == nil {
		t.Fatal("player has private catalog access")
	}
}

func TestVulkanMigration(t *testing.T) {
	g := Game{Mods: &Package{}, Packages: map[string]Package{"windows": {Entry: "cstrike_win64.exe"}, "linux": {}}, Minimum: map[string]Minimum{"linux": {RAMMiB: 2048, CPUMHz: 1700, GPUReview: "Grafikkarte ab DirectX 8.1 (Windows-Spiel) · Für Proton zusätzlich Vulkan-Treiber prüfen"}}}
	g.propRequirements()
	m := g.Minimum["linux"]
	if !m.Vulkan || m.GPUReview != "" || m.RAMMiB != 2048 {
		t.Fatal(m)
	}
	for version, want := range map[string]string{"1.4": pass, "1.3": unknown} {
		rig := Hardware{MHz: 3000, RAMMiB: 4096, VulkanGPU: "Adapter", VulkanVersion: version}
		available := true
		if got := assess(Card{Minimum: &m, Available: &available}, rig); got.State != want {
			t.Fatal(got)
		}
	}
}

func TestProfileContinuity(t *testing.T) {
	root := t.TempDir()
	old := filepath.Join(root, "wheel-of-zocken")
	next := filepath.Join(root, "zockrad")
	if profileDir(root) != next {
		t.Fatal("unexpected new profile")
	}
	must(t, os.Mkdir(old, 0700))
	if profileDir(root) != old {
		t.Fatal("existing profile lost")
	}
	must(t, os.Mkdir(next, 0700))
	if profileDir(root) != next {
		t.Fatal("explicit new profile ignored")
	}
}
