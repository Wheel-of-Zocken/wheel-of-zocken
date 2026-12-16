package main

import (
	"bytes"
	"encoding/json"
	"image"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestPrivateEventCatalog(t *testing.T) {
	dir, storage := t.TempDir(), t.TempDir()
	h, e := loadHost(dir, storage)
	must(t, e)
	fixtures, e := fixtureGames(storage)
	must(t, e)
	must(t, h.saveCatalog(fixtures))
	if len(h.E.Games) != 0 {
		t.Fatal("adding games scheduled them automatically")
	}
	must(t, h.selectGame(fixtures[0].Alias, true))
	h, e = loadHost(dir, storage)
	must(t, e)
	if len(h.E.Games) != 1 || len(h.catalog) != 2 || !h.catalogState().Items[0].Selected {
		t.Fatal("selection lost")
	}
	view := h.view(runtime.GOOS, true)
	if len(view.Games) != 1 || view.Games[0].Name != "" || view.Games[0].Alias != fixtures[0].Alias {
		t.Fatal(view)
	}
	p, e := openPreshare(t.TempDir())
	must(t, e)
	share, e := p.snapshot(h, runtime.GOOS)
	must(t, e)
	for _, block := range fixtures[1].Packages["web"].Chunks {
		if _, err := os.Stat(filepath.Join(p.folder(share), block)); !os.IsNotExist(err) {
			t.Fatal("shared unscheduled game")
		}
	}
	must(t, h.selectGame(fixtures[0].Alias, false))
	must(t, h.selectGame(fixtures[1].Alias, true))
	if len(h.E.Games) != 1 || h.E.Games[0].Alias != fixtures[1].Alias {
		t.Fatal("wrong selection")
	}
	_, e = h.join("Ada", token())
	must(t, e)
	if h.selectGame(fixtures[0].Alias, true) == nil {
		t.Fatal("selection changed during event")
	}
}

func TestControllerAddAndOfflineArt(t *testing.T) {
	h, e := loadHost(t.TempDir(), t.TempDir())
	must(t, e)
	src := t.TempDir()
	must(t, os.WriteFile(filepath.Join(src, "game"), []byte("test"), 0700))
	var buf bytes.Buffer
	must(t, png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 2, 3))))
	poster := filepath.Join(t.TempDir(), "art.png")
	must(t, os.WriteFile(poster, buf.Bytes(), 0600))
	recipe := Recipe{Alias: "red-fox", Name: "Party", Teams: 1, MinPerTeam: 1, MaxPerTeam: 4, Rules: "play", Requirements: "4 GB", Cover: poster, Poster: poster, Platforms: map[string]Source{runtime.GOOS: {Directory: src, Entry: "game", Runner: "native"}}}
	must(t, h.prepare(collectionRequest{Mode: "game", CatalogOnly: true, Game: recipe}))
	deadline := time.Now().Add(10 * time.Second)
	for {
		h.mu.Lock()
		state := h.catalogState()
		h.mu.Unlock()
		if !state.Preparing {
			if state.Error != "" || len(state.Items) != 1 || state.Items[0].Selected {
				t.Fatal(state)
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("preparation timed out")
		}
		time.Sleep(10 * time.Millisecond)
	}
	must(t, h.selectGame(recipe.Alias, true))
	srv := httptest.NewServer(h.handler())
	defer srv.Close()
	path := "/posters/" + h.E.ID + "/" + recipe.Alias
	for _, ref := range []string{path, "/catalog/art/red-fox/cover", "/library"} {
		res, e := http.Get(srv.URL + ref)
		must(t, e)
		res.Body.Close()
		if res.StatusCode != 404 {
			t.Fatal("private art leak", ref)
		}
	}
	if h.view(runtime.GOOS, true).Games[0].Poster != "" {
		t.Fatal("unrevealed poster")
	}
	h.mu.Lock()
	h.E.Seen[recipe.Alias] = true
	h.mu.Unlock()
	g := h.view(runtime.GOOS, true).Games[0]
	if g.Poster != path {
		t.Fatal(g.Poster)
	}
	c := libraryClient(t, t.TempDir())
	c.link = Link{Event: h.E.ID, Host: srv.URL}
	must(t, c.remember(h.E.ID, g, g.Packages["local"]))
	srv.Close()
	c = libraryClient(t, c.cache)
	info, e := c.info(false)
	must(t, e)
	art := info.Items[0]
	if art.Poster == "" || art.Cover == "" {
		t.Fatal("missing offline artwork")
	}
	a := App{client: c}
	local := httptest.NewServer(a.local())
	defer local.Close()
	res, e := http.Get(local.URL + art.Poster)
	must(t, e)
	b, e := io.ReadAll(res.Body)
	must(t, e)
	res.Body.Close()
	if !bytes.Equal(b, buf.Bytes()) {
		t.Fatal("offline poster changed")
	}
	res, e = http.Post(local.URL+"/library/art/"+art.ID, "image/png", bytes.NewReader(b))
	must(t, e)
	res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatal("custom poster")
	}
	_, e = c.libraryAction(libraryRequest{Op: "favorite", ID: art.ID})
	must(t, e)
	c = libraryClient(t, c.cache)
	info, e = c.info(false)
	must(t, e)
	rendered, _ := json.Marshal(info)
	if !strings.Contains(string(rendered), `"Favorite":true`) || info.Items[0].Custom == "" {
		t.Fatal("missing local preferences")
	}
	_, e = c.libraryAction(libraryRequest{Op: "resetArt", ID: art.ID})
	must(t, e)
	if c.artURL(art.ID, "custom") != "" || c.artURL(art.ID, "poster") == "" {
		t.Fatal("reset")
	}
}
