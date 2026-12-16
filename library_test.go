package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

func libraryClient(t *testing.T, cache string) *Client {
	t.Helper()
	p, e := openPreshare(cache)
	must(t, e)
	c := &Client{cache: cache, internet: p, verified: map[string]bool{}, status: map[string]Status{}}
	must(t, c.loadLibrary())
	return c
}

func installedFixture(t *testing.T) (*Client, string, Package) {
	t.Helper()
	c := libraryClient(t, t.TempDir())
	shared, e := pack(fstest.MapFS{"assets/map": {Data: []byte("level")}, "assets/music": {Data: []byte("music")}}, "", c.blocksDir())
	must(t, e)
	p, e := pack(fstest.MapFS{"run": {Data: []byte("hello")}}, "run", c.blocksDir())
	must(t, e)
	p.Shared = &shared
	dir := c.dir(View{ID: "event"}, p)
	must(t, os.MkdirAll(filepath.Dir(dir), 0700))
	must(t, install(p, c.blocksDir(), dir))
	must(t, c.remember("event", Card{Alias: "red-fox", Name: "Party"}, p))
	return c, filepath.Base(dir), p
}

func TestLibraryRepair(t *testing.T) {
	c, id, p := installedFixture(t)
	dir := filepath.Join(c.gamesDir(), id)
	path := func(name string) string { return filepath.Join(dir, name) }
	before, e := os.Stat(path("assets/music"))
	must(t, e)
	must(t, os.WriteFile(path("assets/map"), []byte("xxxxx"), 0600))
	must(t, os.Remove(path("run")))
	must(t, os.WriteFile(path("save"), []byte("keep"), 0600))
	for _, repair := range []bool{false, true} {
		r, e := c.check(id, p, repair)
		must(t, e)
		if r.Checked != 3 || r.Damaged != 2 || (repair && r.Repaired != 2) {
			t.Fatal(r)
		}
		if !repair {
			if _, e = os.Stat(path("run")); !os.IsNotExist(e) {
				t.Fatal("verify changed files")
			}
		}
	}
	r, e := c.check(id, p, false)
	must(t, e)
	if r.Damaged != 0 {
		t.Fatal(r)
	}
	after, e := os.Stat(path("assets/music"))
	must(t, e)
	if !os.SameFile(before, after) {
		t.Fatal("rewrote healthy file")
	}
	data, e := os.ReadFile(path("save"))
	must(t, e)
	if string(data) != "keep" {
		t.Fatal("changed user file")
	}
	if runtime.GOOS != "windows" {
		outside := t.TempDir()
		must(t, os.Rename(path("assets"), path("original")))
		must(t, os.Symlink(outside, path("assets")))
		if _, err := c.check(id, p, true); err == nil {
			t.Fatal("followed link outside game")
		}
	}
}

func TestLibraryStorage(t *testing.T) {
	c, id, p := installedFixture(t)
	home, e := filepath.EvalSymlinks(t.TempDir())
	must(t, e)
	old := c.gamesDir()
	must(t, os.WriteFile(filepath.Join(old, "unrelated"), []byte("untouched"), 0600))
	share := internetShare{ID: hash([]byte("event")), Mode: "receiveonly"}
	must(t, os.MkdirAll(c.internet.folder(share), 0700))
	chunk := p.Chunks[0]
	must(t, os.Link(filepath.Join(c.blocksDir(), chunk), filepath.Join(c.internet.folder(share), chunk)))
	c.catalogRevision = "cached"
	if e := c.move("games", old); e == nil {
		t.Fatal("nested move")
	}
	must(t, c.move("games", home))
	must(t, c.move("downloads", home))
	if c.catalogRevision != "" {
		t.Fatal("stale catalog")
	}
	if _, err := os.Stat(filepath.Join(old, id)); !os.IsNotExist(err) {
		t.Fatal("old game retained")
	}
	_, e = os.Stat(filepath.Join(old, "unrelated"))
	must(t, e)
	c = libraryClient(t, c.cache)
	if c.gamesDir() != filepath.Join(home, "Zockrad-Spiele") || c.blocksDir() != filepath.Join(home, "Zockrad-Downloads", "blocks") {
		t.Fatal("storage preference lost")
	}
	a, e := os.Stat(filepath.Join(c.internet.folder(share), chunk))
	must(t, e)
	b, e := os.Stat(filepath.Join(c.blocksDir(), chunk))
	must(t, e)
	if !os.SameFile(a, b) {
		t.Fatal("duplicate ciphertext")
	}
	r, e := c.check(id, p, false)
	must(t, e)
	if r.Damaged != 0 {
		t.Fatal(r)
	}
	next := t.TempDir()
	must(t, os.Mkdir(filepath.Join(next, "Zockrad-Spiele"), 0700))
	if e := c.move("games", next); e == nil {
		t.Fatal("overwriting existing target")
	}
	if _, e = c.check(id, p, false); e != nil {
		t.Fatal(e)
	}
}
func TestLibraryFailureKeepsOriginal(t *testing.T) {
	c, id, p := installedFixture(t)
	must(t, os.Remove(filepath.Join(c.cache, "library.json")))
	must(t, os.Mkdir(filepath.Join(c.cache, "library.json"), 0700))
	if err := c.move("games", t.TempDir()); err == nil {
		t.Fatal("move despite settings failure")
	}
	r, err := c.check(id, p, false)
	must(t, err)
	if r.Damaged != 0 || c.library.Games != "" {
		t.Fatal("original lost")
	}
}
func TestLocalLaunchCommand(t *testing.T) {
	c, id, p := installedFixture(t)
	command := `wrapper %command% -name "Team One"`
	_, err := c.libraryAction(libraryRequest{Op: "command", ID: id, Command: command})
	must(t, err)
	c = libraryClient(t, c.cache)
	args, err := launchArgs(c.library.Items[id].Command, []string{"proton", "run", "My Game.exe"})
	must(t, err)
	if !slices.Equal(args, []string{"wrapper", "proton", "run", "My Game.exe", "-name", "Team One"}) {
		t.Fatal(args)
	}
	if _, err = launchArgs(`"bad`, nil); err == nil {
		t.Fatal("invalid quoting")
	}
	out, err := c.info(true)
	must(t, err)
	b, err := json.Marshal(out)
	must(t, err)
	if strings.Contains(string(b), p.Chunks[0]) || strings.Contains(string(b), `"Key"`) {
		t.Fatal("private package returned")
	}
	_, err = c.libraryAction(libraryRequest{Op: "command", ID: id})
	must(t, err)
	if c.library.Items[id].Command != "" {
		t.Fatal("command not reset")
	}
}

func TestOfflineLaunch(t *testing.T) {
	if os.Getenv("WOZ_LAUNCH_CHILD") == "yes" {
		must(t, os.WriteFile("launched", []byte(os.Args[len(os.Args)-1]), 0600))
		return
	}
	c, id, _ := installedFixture(t)
	exe, e := os.Executable()
	must(t, e)
	t.Setenv("WOZ_LAUNCH_CHILD", "yes")
	_, e = c.libraryAction(libraryRequest{Op: "command", ID: id, Command: `"` + exe + `" -test.run=^TestOfflineLaunch$ -- "test argument"`})
	must(t, e)
	c = libraryClient(t, c.cache)
	_, e = c.libraryAction(libraryRequest{Op: "play", ID: id})
	must(t, e)
	deadline := time.Now().Add(20 * time.Second)
	for {
		c.disk.Lock()
		running := c.running[id]
		c.disk.Unlock()
		if !running {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("launch timeout")
		}
		time.Sleep(20 * time.Millisecond)
	}
	b, e := os.ReadFile(filepath.Join(c.gamesDir(), id, "launched"))
	must(t, e)
	if string(b) != "test argument" {
		t.Fatal("wrong arguments")
	}
}

func TestOfflineRequirementsReassessed(t *testing.T) {
	c, _, p := installedFixture(t)
	card := Card{Alias: "red-fox", Name: "Party", Requirements: "8 GiB", Minimum: &Minimum{RAMMiB: 8192, CPUAny: true, GPUAny: true}}
	must(t, c.remember("event", card, p))
	offline := libraryClient(t, c.cache)
	for ram, want := range map[int64]string{4096: fail, 16384: pass} {
		offline.hardware.Store(&Hardware{RAMMiB: ram})
		info, err := offline.info(false)
		must(t, err)
		if len(info.Items) != 1 || info.Items[0].Requirements != "8 GiB" || info.Items[0].Compatibility == nil || info.Items[0].Compatibility.State != want {
			t.Fatalf("incorrect offline compatibility for %d MiB", ram)
		}
	}
}
