package main

import (
	"bytes"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
)

func preparedHost(dir, storage string) (*Host, error) {
	h, e := loadHost(dir, storage)
	if e != nil {
		return nil, e
	}
	h.E.Games, e = demoGames(storage)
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
	mux := http.NewServeMux()
	mux.HandleFunc("GET /blocks/{id}", serveBlocks(store))
	seed := httptest.NewServer(mux)
	defer seed.Close()
	corrupt := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte("bad")) }))
	defer corrupt.Close()
	for _, part := range layers(overlay) {
		for _, id := range part.Chunks {
			must(t, c.fetch(id, []string{corrupt.URL, seed.URL}))
		}
	}
	// Simulate process restart with the origin offline. Disk blocks are verified again.
	c.verified = map[string]bool{}
	for _, part := range layers(overlay) {
		for _, id := range part.Chunks {
			must(t, c.fetch(id, nil))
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
	for _, s := range []string{cred, "Signaljagd", "Codeknacker", "Packages", "MinPerTeam"} {
		if strings.Contains(string(raw), s) {
			t.Fatal("leak", s)
		}
	}
	for _, path := range []string{"/action", "/host", "/covers/" + h.E.ID + "/" + h.E.Games[0].Alias} {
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
	handler := h.handler()
	offline := false
	// Disable only origin block delivery. Controller membership and reveals remain live.
	var gate sync.RWMutex
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gate.RLock()
		down := offline
		gate.RUnlock()
		if down && strings.HasPrefix(r.URL.Path, "/blocks/") {
			http.NotFound(w, r)
			return
		}
		handler.ServeHTTP(w, r)
	}))
	defer origin.Close()
	client := func(name string) *Client {
		c := &Client{cache: t.TempDir(), status: map[string]Status{}, verified: map[string]bool{}}
		c.link = Link{Event: h.E.ID, Host: origin.URL, Credential: token()}
		must(t, call("POST", origin.URL+"/join", "", map[string]string{"Name": name, "Credential": c.link.Credential}, &c.link.ID))
		return c
	}
	seed := client("Seed")
	mux := http.NewServeMux()
	mux.HandleFunc("GET /blocks/{id}", serveBlocks(filepath.Join(seed.cache, "blocks")))
	server := httptest.NewServer(mux)
	defer server.Close()
	_, seed.peerPort, _ = net.SplitHostPort(server.Listener.Addr().String())
	seed.syncOnce()
	gate.Lock()
	offline = true
	gate.Unlock()
	other := client("Peer")
	other.syncOnce()
	for _, s := range other.status {
		if s.Error != "" || s.Have != s.Total || s.Ready {
			t.Fatal("preload", s)
		}
	}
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
}
