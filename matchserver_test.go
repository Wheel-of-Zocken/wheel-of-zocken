package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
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

func TestMatchServerRestrictions(t *testing.T) {
	p := Package{Entry: "game", Profile: &LaunchProfile{Server: &ServerProfile{Entry: "host", Choices: []string{"first", "second"}, Port: 12345}}}
	h := Host{E: Event{Selected: "one", Phase: "spin", Games: []Game{{Alias: "one", Packages: map[string]Package{runtime.GOOS: p}}}}}
	if h.matchAction("start", "first") == nil {
		t.Fatal("premature server start")
	}
	h.E.Seen = map[string]bool{"one": true}
	h.E.Phase = "brief"
	if h.matchAction("start", "unlisted") == nil || h.desk().Server == nil {
		t.Fatal("invalid option or missing server")
	}
	h.match = &matchServer{alias: "one", address: "192.168.10.100:12345", ready: true}
	if !h.view("linux", false).ManagedServer || h.matchAction("start", "second") == nil {
		t.Fatal("server state")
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
