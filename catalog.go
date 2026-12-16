package main

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

// The host's catalog stays private. Only the event's chosen games ever enter
// Host.view, the wheel, or a new Syncthing snapshot.
type catalogItem struct {
	SourceServer, PropHunt, Playable bool
	Alias, Name, Cover, Poster       string
	Selected                         bool
}
type catalogView struct {
	Items               []catalogItem
	Editable, Preparing bool
	Error               string
}

func (h *Host) loadCatalog() error {
	b, err := os.ReadFile(filepath.Join(h.dir, "catalog.json"))
	if err == nil {
		if err = json.Unmarshal(b, &h.catalog); err != nil {
			return err
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	for i := range h.catalog {
		h.catalog[i].propRequirements()
	}
	h.catalog = mergeGames(h.catalog, h.E.Games)
	return nil
}
func mergeGames(existing, additional []Game) []Game {
	out := slices.Clone(existing)
	for _, g := range additional {
		i := slices.IndexFunc(out, func(a Game) bool { return a.Alias == g.Alias })
		if i < 0 {
			out = append(out, g)
		} else {
			out[i] = g
		}
	}
	return out
}
func (h *Host) saveCatalog(games []Game) error {
	if err := saveJSON(filepath.Join(h.dir, "catalog.json"), games); err != nil {
		return err
	}
	h.catalog = games
	return nil
}
func (h *Host) editable() bool {
	return !h.preparing && h.E.Phase == "lobby" && h.E.Round == 1 && len(h.E.Players) == 0 && len(h.E.Seen) == 0
}
func (h *Host) catalogState() catalogView {
	state := catalogView{Preparing: h.preparing, Editable: h.editable(), Error: h.preparationError}
	for _, g := range h.catalog {
		pkg, available := g.Packages[runtime.GOOS]
		item := catalogItem{SourceServer: pkg.Entry == "cstrike_win64.exe", PropHunt: g.Mods != nil, Playable: available && pkg.Entry != "" && pkg.Runner != "web", Alias: g.Alias, Name: g.Name, Cover: "/catalog/art/" + g.Alias + "/cover"}
		if g.Poster != "" {
			item.Poster = "/catalog/art/" + g.Alias + "/poster"
		}
		item.Selected = slices.ContainsFunc(h.E.Games, func(active Game) bool { return active.Alias == g.Alias })
		state.Items = append(state.Items, item)
	}
	return state
}
func (h *Host) selectGame(alias string, selected bool) error {
	if !h.editable() {
		return errors.New("Event-Auswahl vor dem ersten Beitritt ändern")
	}
	i := slices.IndexFunc(h.catalog, func(g Game) bool { return g.Alias == alias })
	if i < 0 {
		return errors.New("Spiel nicht im Katalog")
	}
	return h.transaction(func() error {
		if selected {
			h.E.Games = mergeGames(h.E.Games, []Game{h.catalog[i]})
		} else {
			h.E.Games = slices.DeleteFunc(h.E.Games, func(g Game) bool { return g.Alias == alias })
		}
		return nil
	})
}

// A second wheel entry reuses the original manifests and keys. No source
// directory, repack or additional Syncthing folder is needed.
func (h *Host) teamCompetition(base, alias string) error {
	if !h.editable() || !aliasPattern.MatchString(alias) || slices.ContainsFunc(h.catalog, func(g Game) bool { return g.Alias == alias }) {
		return errors.New("Vor dem ersten Beitritt einen freien Alias wählen")
	}
	for _, g := range h.catalog {
		if g.Alias != base || g.Mods == nil || g.Packages["windows"].Entry != "cstrike_win64.exe" {
			continue
		}
		g.Alias = alias
		g.Name = "Counter-Strike: Source · Teamwettkampf"
		g.Rules = "T gegen CT. Gewinnt die Runde durch das Kartenziel oder indem ihr das gegnerische Team ausschaltet."
		g.Mods = nil
		packages := map[string]Package{}
		for platform, p := range g.Packages {
			p.Mode = alias
			packages[platform] = p
		}
		g.Packages = packages
		return h.saveCatalog(mergeGames(h.catalog, []Game{g}))
	}
	return errors.New("CS:S mit Prop Hunt als Grundlage auswählen")
}

func (a *App) catalogRoutes(mux *http.ServeMux) {
	host := func() *Host { a.mu.Lock(); defer a.mu.Unlock(); return a.host }
	mux.HandleFunc("POST /catalog", func(w http.ResponseWriter, r *http.Request) {
		h := host()
		if h == nil {
			http.NotFound(w, r)
			return
		}
		var in struct {
			Alias, TeamBase string
			Selected        bool
		}
		if e := readBody(w, r, &in); e != nil {
			respond(w, nil, e)
			return
		}
		h.mu.Lock()
		defer h.mu.Unlock()
		var err error
		if in.TeamBase != "" {
			err = h.teamCompetition(in.TeamBase, in.Alias)
		} else if in.Alias != "" {
			err = h.selectGame(in.Alias, in.Selected)
		}
		respond(w, h.catalogState(), err)
	})
	mux.HandleFunc("GET /catalog/art/{alias}/{kind}", func(w http.ResponseWriter, r *http.Request) {
		h := host()
		if h == nil {
			http.NotFound(w, r)
			return
		}
		h.mu.Lock()
		var art string
		for _, g := range h.catalog {
			if g.Alias == r.PathValue("alias") {
				art = g.Cover
				if r.PathValue("kind") == "poster" {
					art = g.Poster
				}
				break
			}
		}
		h.mu.Unlock()
		_, data, _ := strings.Cut(art, ";base64,")
		raw, err := base64.StdEncoding.DecodeString(data)
		if err != nil || artworkType(raw) == "" {
			http.NotFound(w, r)
			return
		}
		serveArtwork(w, raw)
	})
}
