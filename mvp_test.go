package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

func fixtureGames(storage string) ([]Game, error) {
	var games []Game
	for _, id := range []string{"a", "b"} {
		p, e := pack(fstest.MapFS{"index.html": {Data: []byte(id)}}, "index.html", storage)
		if e != nil {
			return nil, e
		}
		p.Runner = "web"
		games = append(games, Game{Alias: "test-" + id, Name: "Fixture-" + id, Rules: "test", Teams: 2, MinPerTeam: 1, MaxPerTeam: 32, Packages: map[string]Package{"web": p}})
	}
	return games, nil
}
func preparedHost(dir, storage string) (*Host, error) {
	h, e := loadHost(dir, storage)
	if e != nil {
		return nil, e
	}
	h.E.Games, e = fixtureGames(storage)
	if e != nil {
		return nil, e
	}
	return h, h.persist()
}
func must(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func TestEventLifecycle(t *testing.T) {
	dir := t.TempDir()
	storage := t.TempDir()
	h, e := preparedHost(dir, storage)
	must(t, e)
	post := func(a Action) { t.Helper(); must(t, h.act(a)) }
	creds := []string{token(), token(), token(), token()}
	for i, n := range []string{"Ada", "Bao", "Cem", "Dia"} {
		_, e = h.join(n, creds[i])
		must(t, e)
	}
	id, e := h.join("Spitzname", creds[0])
	must(t, e)
	if h.E.Players[0].Name != "Ada" || len(h.E.Players) != 4 {
		t.Fatal("Rejoin changed identity")
	}
	post(Action{Op: "rename", Name: "Ada L.", ID: id})
	post(Action{Op: "scheme", Scheme: "rising"})
	for round := 1; round <= 2; round++ {
		post(Action{Op: "spin"})
		g := h.current()
		v := h.view("windows", true)
		for _, c := range v.Games {
			if c.Alias == g.Alias && (c.Name != "" || c.Packages["local"].Entry != "" || len(c.Packages["local"].Key) > 0) {
				t.Fatal("early reveal")
			}
		}
		h.E.Until = now() - 1
		must(t, h.advance())
		if !h.E.Seen[g.Alias] || h.E.Phase != "brief" {
			t.Fatal("missing reveal")
		}
		counts := map[int]int{}
		for _, p := range h.E.Players {
			counts[p.Team]++
		}
		if counts[1] != 2 || counts[2] != 2 {
			t.Fatal(counts)
		}
		post(Action{Op: "practice", Seconds: 10})
		h.E.Until = now() - 1
		must(t, h.advance())
		post(Action{Op: "match"})
		post(Action{Op: "win", Team: 1})
		if h.act(Action{Op: "win", Team: 1}) == nil {
			t.Fatal("duplicate win")
		}
		post(Action{Op: "next"})
		for _, p := range h.E.Players {
			if p.Team != 0 {
				t.Fatal("old team")
			}
		}
	}
	restored, e := loadHost(dir, storage)
	must(t, e)
	sum := 0
	for _, p := range restored.E.Players {
		sum += p.Points
	}
	if sum != 6 || restored.E.Phase != "finished" {
		t.Fatal(sum, restored.E.Phase)
	}
}
func TestSharedPackageAndPeerRecovery(t *testing.T) {
	store := t.TempDir()
	common := randomBytes(chunkSize + 1000)
	p, e := pack(fstest.MapFS{"bin/game.exe": &fstest.MapFile{Data: common}}, "", store)
	must(t, e)
	overlay, e := pack(fstest.MapFS{"platform/settings": &fstest.MapFile{Data: []byte("linux")}}, "", store)
	must(t, e)
	overlay.Shared = &p
	overlay.Entry = "bin/game.exe"
	overlay.Runner = "proton"
	c := Client{cache: t.TempDir(), verified: map[string]bool{}}
	c.internet, _ = openPreshare(c.cache)
	share := internetShare{ID: hash([]byte("test")), Mode: "receiveonly"}
	c.internet.settings.Shares = []internetShare{share}
	must(t, os.MkdirAll(filepath.Dir(c.internet.folder(share)), 0700))
	must(t, os.Rename(store, c.internet.folder(share)))
	for _, part := range layers(overlay) {
		for _, id := range part.Chunks {
			must(t, c.fetch(id))
		}
	}
	// Simulate process restart with the origin offline. Disk blocks are verified again.
	c.verified = map[string]bool{}
	for _, part := range layers(overlay) {
		for _, id := range part.Chunks {
			must(t, c.fetch(id))
		}
	}
	target := filepath.Join(t.TempDir(), "game")
	must(t, install(overlay, filepath.Join(c.cache, "blocks"), target))
	b, e := os.ReadFile(filepath.Join(target, "bin", "game.exe"))
	must(t, e)
	if !bytes.Equal(b, common) {
		t.Fatal("shared payload mismatch")
	}
	b, e = os.ReadFile(filepath.Join(target, "platform", "settings"))
	must(t, e)
	if string(b) != "linux" {
		t.Fatal("overlay mismatch")
	}
	must(t, os.WriteFile(filepath.Join(c.cache, "blocks", p.Chunks[0]), []byte("corrupt"), 0600))
	bad := filepath.Join(t.TempDir(), "bad")
	if install(overlay, filepath.Join(c.cache, "blocks"), bad) == nil {
		t.Fatal("corrupt install accepted")
	}
	if _, e = os.Stat(bad); !os.IsNotExist(e) {
		t.Fatal("partial installation visible")
	}
}
func TestPublicSurface(t *testing.T) {
	h, e := preparedHost(t.TempDir(), t.TempDir())
	must(t, e)
	srv := httptest.NewServer(h.handler())
	defer srv.Close()
	cred := token()
	var id string
	must(t, call("POST", srv.URL+"/join", "", map[string]string{"Name": "A", "Credential": cred}, &id))
	var v View
	must(t, call("GET", srv.URL+"/event?platform=windows", cred, nil, &v))
	for _, g := range v.Games {
		p := g.Packages["local"]
		if len(p.Chunks) == 0 || p.Key != nil || p.Entry != "" || g.Cover != "" {
			t.Fatal("sealed manifest")
		}
	}
	var raw json.RawMessage
	must(t, call("GET", srv.URL+"/event", "", nil, &raw))
	for _, s := range []string{cred, "Fixture-a", "Fixture-b", "Packages", "MinPerTeam"} {
		if strings.Contains(string(raw), s) {
			t.Fatal("leak", s)
		}
	}
	for _, path := range []string{"/action", "/host", "/events", "/preferences", "/desktop", "/projector", "/covers/" + h.E.ID + "/" + h.E.Games[0].Alias} {
		res, e := http.Get(srv.URL + path)
		must(t, e)
		res.Body.Close()
		if res.StatusCode != 404 {
			t.Fatal(path, res.StatusCode)
		}
	}
}

func TestLANPeerSeedsWithoutOrigin(t *testing.T) {
	storage := t.TempDir()
	h, e := preparedHost(t.TempDir(), storage)
	must(t, e)
	h.transfer, _ = openPreshare(t.TempDir())
	loopbackTransport(h.transfer)
	cleanupTestSync(t, h.transfer)
	origin := httptest.NewServer(h.handler())
	defer origin.Close()
	client := func(name string) *Client {
		c := &Client{cache: t.TempDir(), status: map[string]Status{}, verified: map[string]bool{}}
		c.internet, _ = openPreshare(c.cache)
		loopbackTransport(c.internet)
		cleanupTestSync(t, c.internet)
		c.link = Link{Event: h.E.ID, Host: origin.URL, Credential: token()}
		must(t, call("POST", origin.URL+"/join", "", map[string]string{"Name": name, "Credential": c.link.Credential}, &c.link.ID))
		return c
	}
	seed := client("Seed")
	other := client("Peer")
	wait := func(c *Client) {
		t.Helper()
		deadline := time.Now().Add(60 * time.Second)
		for time.Now().Before(deadline) {
			c.syncOnce()
			ready := len(c.status) == len(h.E.Games)
			for _, s := range c.status {
				ready = ready && s.Have == s.Total && s.Have > 0
			}
			if ready {
				return
			}
			time.Sleep(200 * time.Millisecond)
		}
		t.Fatal("LAN download timed out", c.status)
	}
	wait(seed)
	if len(seed.library.Items) != 0 {
		t.Fatal("unrevealed game exposed")
	}
	must(t, seed.move("downloads", t.TempDir()))
	// Add the second device with only the first player serving game bytes.
	must(t, other.connectLAN(other.link, runtime.GOOS, nil))
	must(t, seed.connectLAN(seed.link, runtime.GOOS, nil))
	h.transfer.mu.Lock()
	h.transfer.stopLocked()
	h.transfer.mu.Unlock()
	// Keep membership/control online; repeatedly polling registerLAN would
	// restart the controller engine. Wait for the seed to deliver both games first.
	deadline := time.Now().Add(60 * time.Second)
	for _, g := range h.E.Games {
		for _, id := range g.Packages["web"].Chunks {
			for other.fetch(id) != nil {
				if time.Now().After(deadline) {
					t.Fatal("LAN seed transfer timed out")
				}
				time.Sleep(200 * time.Millisecond)
			}
		}
	}
	wait(other)
	h.mu.Lock()
	must(t, h.act(Action{Op: "spin"}))
	h.E.Until = now() - 1
	must(t, h.advance())
	alias := h.E.Selected
	h.mu.Unlock()
	other.syncOnce()
	if !other.status[alias].Ready {
		t.Fatal("peer reveal", other.status[alias])
	}
	if len(other.library.Items) != 1 {
		t.Fatal("expected one revealed title")
	}
	for id, g := range other.library.Items {
		block := g.Package.Chunks[0]
		must(t, os.WriteFile(filepath.Join(other.blocksDir(), block), []byte("broken"), 0600))
		for _, share := range other.internet.lan {
			must(t, os.WriteFile(filepath.Join(other.internet.folder(share), block), []byte("broken"), 0600))
		}
		must(t, os.Remove(filepath.Join(other.gamesDir(), id, g.Package.Entry)))
		result, err := other.check(id, g.Package, true)
		must(t, err)
		if result.Repaired != 1 {
			t.Fatal(result)
		}
	}
}
