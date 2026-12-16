package main

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"time"
)

type preset struct {
	URL, Digest, Root, Entry, Cover string
	Game                            Game
	Minimum                         Minimum
}

var pcGames = []preset{
	{
		URL:    "https://github.com/teeworlds/teeworlds/releases/download/0.7.5/teeworlds-0.7.5-win64.zip",
		Digest: "83cd75884a0e8339b4910da1bfe4d737af794d35600cd065e7c2222750b37585",
		Root:   "teeworlds-0.7.5-win64", Entry: "teeworlds.exe", Cover: "data/ui/menuimages/play_game.png",
		Minimum: Minimum{Arch: "amd64", CPUMHz: 1400, RAMMiB: 512, GPUReview: "OpenGL-Unterstützung prüfen. Der Herausgeber nennt kein GPU-Modell."},
		Game: Game{Alias: "iron-comet", Name: "Teeworlds", SourceURL: "https://store.steampowered.com/app/380840/Teeworlds/",
			Rules: "Die Regie startet teeworlds_srv. Verbindet euch im LAN-Browser und spielt Team-Deathmatch auf der angesagten Karte.",
			Teams: 2, MinPerTeam: 1, MaxPerTeam: 8},
	},
	{
		URL:    "https://github.com/SimonN/LixD/releases/download/v0.10.36/lix-0.10.36-win64.zip",
		Digest: "a2c5e369e78b315e9055068ce91e778ea4276a2cce6311caf26356c6f6b4c31d",
		Root:   "lix", Entry: "lix.exe", Cover: "data/images/mainmenubg.png",
		Minimum: Minimum{Arch: "amd64"},
		Game: Game{Alias: "silver-fox", Name: "Lix", SourceURL: "https://github.com/SimonN/LixD/releases/tag/v0.10.36",
			Rules: "Öffnet Netzwerkspiel. Die Regie hostet das Spiel im LAN. Rettet in der vereinbarten Zeit möglichst viele Lix.",
			Teams: 2, MinPerTeam: 1, MaxPerTeam: 4},
	},
}

func preparePCGames(storage string) ([]Game, error) {
	games := make([]Game, 0, len(pcGames))
	layer, err := runtimeLayer(protonParts, storage)
	if err != nil {
		return nil, err
	}
	for _, preset := range pcGames {
		game, e := preparePCGame(preset, storage)
		if e != nil {
			return nil, fmt.Errorf("%s: %w", preset.Game.Name, e)
		}
		linux := game.Packages["linux"]
		linux.Runtime = &layer
		game.Packages["linux"] = linux
		games = append(games, game)
	}
	if pick(2) == 1 {
		games[0].Alias, games[1].Alias = games[1].Alias, games[0].Alias
	}
	return games, nil
}
func preparePCGame(p preset, storage string) (Game, error) {
	g := p.Game
	client := http.Client{Timeout: 4 * time.Minute}
	r, e := client.Get(p.URL)
	if e != nil {
		return g, e
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return g, errors.New(r.Status)
	}
	tmp, e := os.CreateTemp("", "woz-upstream-*.zip")
	if e != nil {
		return g, e
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()
	digest := sha256.New()
	size, e := io.Copy(io.MultiWriter(tmp, digest), io.LimitReader(r.Body, 64<<20))
	if e != nil {
		return g, e
	}
	if hex.EncodeToString(digest.Sum(nil)) != p.Digest {
		return g, errors.New("Prüfsumme des Originalarchivs stimmt nicht")
	}
	z, e := zip.NewReader(tmp, size)
	if e != nil {
		return g, e
	}
	src, e := fs.Sub(z, p.Root)
	if e != nil {
		return g, e
	}
	cover, e := fs.ReadFile(src, p.Cover)
	if e != nil {
		return g, e
	}
	g.Cover = imageURI(cover, "image/png")
	shared, e := pack(src, p.Entry, storage)
	if e != nil {
		return g, e
	}
	shared.Entry = ""
	g.Packages = map[string]Package{"windows": {Shared: &shared, Entry: p.Entry, Runner: "native"}, "linux": {Shared: &shared, Entry: p.Entry, Runner: "proton"}}
	g.Requirements = "x86-64 · Windows oder Linux mit enthaltenem Proton"
	g.Minimum = map[string]Minimum{"windows": p.Minimum, "linux": p.Minimum}
	return g, nil
}

type collectionRequest struct {
	Mode, Path  string
	CatalogOnly bool
	Game        Recipe
}

func (h *Host) prepare(in collectionRequest) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if !h.editable() {
		return errors.New("Sammlung vor dem ersten Beitritt vorbereiten")
	}
	if in.Mode != "native" && in.Mode != "demo" && in.Mode != "file" && in.Mode != "game" {
		return errors.New("Sammlung auswählen")
	}
	h.preparing = true
	h.preparationError = ""
	go func() {
		var games []Game
		var e error
		switch in.Mode {
		case "game":
			games, e = compileRecipes([]Recipe{in.Game}, "", h.storage)
		case "native":
			games, e = preparePCGames(h.storage)
		case "file":
			games, e = compileCollection(in.Path, h.storage)
		case "demo":
			games, e = demoGames(h.storage)
		}
		h.mu.Lock()
		defer h.mu.Unlock()
		if e == nil && in.CatalogOnly {
			for _, g := range games {
				for _, existing := range h.catalog {
					if g.Alias == existing.Alias {
						e = fmt.Errorf("Alias %s ist bereits in der Bibliothek", g.Alias)
						break
					}
				}
			}
		}
		if e == nil {
			e = h.saveCatalog(mergeGames(h.catalog, games))
		}
		if e == nil && !in.CatalogOnly {
			e = h.transaction(func() error { h.E.Games = games; return nil })
		}
		h.preparing = false
		if e != nil {
			h.preparationError = e.Error()
		}
	}()
	return nil
}
