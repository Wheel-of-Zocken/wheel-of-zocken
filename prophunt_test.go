package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestRuntimeLayerPrivacy(t *testing.T) {
	runtimeLayer := Package{Key: randomBytes(32), Bytes: 123, Chunks: []string{"runtime"}}
	shared := Package{Key: randomBytes(32), Bytes: 777, Chunks: []string{"game"}}
	mods := Package{Key: randomBytes(32), Chunks: []string{"server-private"}}
	h := Host{E: Event{ID: "event", Seen: map[string]bool{}, Games: []Game{{Alias: "pigeon", Mods: &mods, Packages: map[string]Package{
		"linux":   {Runner: "proton", Entry: "game.exe", Shared: &shared, Runtime: &runtimeLayer},
		"windows": {Runner: "native", Entry: "game.exe", Shared: &shared},
	}}}}}
	v := h.view("linux", true)
	p := v.Games[0].Packages["local"]
	if p.Runtime == nil || p.Shared == nil || len(p.Runtime.Key) != 0 || len(p.Shared.Key) != 0 || p.Entry != "" || p.Runner != "" {
		t.Fatal("secret in sealed package")
	}
	raw, _ := json.Marshal(v)
	if bytes.Contains(raw, []byte("server-private")) {
		t.Fatal("server archive leaked")
	}
	if h.view("windows", true).Games[0].Packages["local"].Runtime != nil {
		t.Fatal("Windows received runtime")
	}
	h.E.Seen["pigeon"] = true
	p = h.view("linux", true).Games[0].Packages["local"]
	if !bytes.Equal(p.Runtime.Key, runtimeLayer.Key) || len(layers(p)) != 3 {
		t.Fatal("missing runtime")
	}
}

func TestPropServerRestrictions(t *testing.T) {
	h := Host{E: Event{Selected: "pigeon", Phase: "spin", Games: []Game{{Alias: "pigeon", Mods: &Package{}}}}}
	if h.propAction("start", "de_dust2") == nil {
		t.Fatal("premature server start")
	}
	h.E.Seen = map[string]bool{"pigeon": true}
	h.E.Phase = "brief"
	if h.propAction("start", "de_dust2;quit") == nil || h.propAction("start", "../cfg") == nil {
		t.Fatal("invalid map accepted")
	}
	if !h.desk().PropHunt {
		t.Fatal("no server controls")
	}
	h.match = &matchServer{alias: "pigeon", ready: true}
	if !h.view("linux", false).PropServer {
		t.Fatal("ready address missing")
	}
	if h.propAction("start", "cs_office") == nil {
		t.Fatal("duplicate start")
	}
}

func TestPropPluginExtraction(t *testing.T) {
	base := t.TempDir()
	dest := filepath.Join(base, "mod")
	must(t, os.Mkdir(dest, 0700))
	archive := filepath.Join(base, "mod.zip")
	write := func(name string) {
		f, e := os.Create(archive)
		must(t, e)
		z := zip.NewWriter(f)
		w, e := z.Create(name)
		must(t, e)
		_, e = w.Write([]byte("plugin"))
		must(t, e)
		must(t, z.Close())
		must(t, f.Close())
	}
	write("css_hide_and_seek_1.6.0/upload to server/addons/sourcemod/plugins/hide_and_seek.smx")
	must(t, installPlugin(archive, dest))
	b, e := os.ReadFile(filepath.Join(dest, "addons/sourcemod/plugins/hide_and_seek.smx"))
	must(t, e)
	if string(b) != "plugin" {
		t.Fatal("bad plugin")
	}
	write("addons/../../outside")
	if installPlugin(archive, dest) == nil {
		t.Fatal("archive escaped root")
	}
}

func TestRuntimeRejectsCorruptArchive(t *testing.T) {
	dir := t.TempDir()
	base := filepath.Join(dir, ".woz-runtime")
	must(t, os.Mkdir(base, 0700))
	must(t, os.WriteFile(filepath.Join(base, "ge.tar.gz"), []byte("not the pinned package"), 0600))
	if expandRuntime(dir, "proton") == nil {
		t.Fatal("unverified Proton archive accepted")
	}
}
