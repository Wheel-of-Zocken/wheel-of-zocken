package main

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
)

var aliasPattern = regexp.MustCompile("^[a-z0-9][a-z0-9-]{0,47}$")

func importGame(dir, storage, file string) error {
	lock, e := net.Listen("tcp", ":"+port)
	if e != nil {
		return fmt.Errorf("Controller vor Import beenden: %w", e)
	}
	defer lock.Close()
	h, e := loadHost(dir, storage)
	if e != nil {
		return e
	}
	if h.E.Round != 1 || h.E.Phase != "lobby" || len(h.E.Players) > 0 {
		return fmt.Errorf("Import benötigt eine neue Lobby ohne Spieler")
	}
	games, e := compileCollection(file, storage)
	if e != nil {
		return e
	}
	if err := h.saveCatalog(mergeGames(h.catalog, games)); err != nil {
		return err
	}
	h.E.Games = games
	return h.persist()
}
func compileCollection(file, storage string) ([]Game, error) {
	b, e := os.ReadFile(file)
	if e != nil {
		return nil, e
	}
	var recipes []Recipe
	if e = json.Unmarshal(b, &recipes); e != nil {
		return nil, e
	}
	if len(recipes) == 0 {
		return nil, fmt.Errorf("Leere Sammlung")
	}
	return compileRecipes(recipes, filepath.Dir(file), storage)
}
func compileRecipes(recipes []Recipe, base, storage string) ([]Game, error) {
	path := func(s string) string {
		if filepath.IsAbs(s) {
			return s
		}
		return filepath.Join(base, s)
	}
	var games []Game
	runtimes := map[string]*Package{}
	// Only reuse a directory within this import. A later import can contain
	// modified files even when its path is unchanged.
	packed := map[string]Package{}
	packDir := func(dir string) (Package, error) {
		key, err := filepath.Abs(path(dir))
		if err != nil {
			return Package{}, err
		}
		if p, ok := packed[key]; ok {
			return p, nil
		}
		p, err := pack(os.DirFS(key), "", storage)
		if err == nil {
			packed[key] = p
		}
		return p, err
	}
	aliases := map[string]bool{}
	for _, r := range recipes {
		if r.PropHunt {
			if r.Common == "" {
				return nil, fmt.Errorf("Spielordner benötigt")
			}
			for _, file := range []string{"cstrike_win64.exe", "srcds_win64.exe", "cstrike/steam.inf", "cstrike/maps/de_dust2.bsp"} {
				if st, e := os.Stat(filepath.Join(path(r.Common), file)); e != nil || !st.Mode().IsRegular() {
					return nil, fmt.Errorf("CS:S-Datei fehlt: %s", file)
				}
			}
			r.Platforms = map[string]Source{"windows": {Entry: "cstrike_win64.exe"}, "linux": {Entry: "cstrike_win64.exe", Runner: "proton"}, "darwin": {Entry: "cstrike_win64.exe", Runner: "mac-wine"}}
			r.Teams = 2
		}
		if !aliasPattern.MatchString(r.Alias) || aliases[r.Alias] || r.Name == "" || r.Requirements == "" || r.Rules == "" || r.Teams < 1 || r.Teams > 32 || r.MinPerTeam < 1 || r.MaxPerTeam < r.MinPerTeam || r.MaxPerTeam > 256 || len(r.Platforms) == 0 {
			return nil, fmt.Errorf("Ungültige Spielbeschreibung: %s", r.Alias)
		}
		aliases[r.Alias] = true
		art, e := os.ReadFile(path(r.Cover))
		if e != nil {
			return nil, e
		}
		mime := http.DetectContentType(art)
		if (mime != "image/jpeg" && mime != "image/png" && mime != "image/webp") || len(art) > 2<<20 {
			return nil, fmt.Errorf("Cover muss PNG, JPEG oder WebP bis 2 MiB sein")
		}
		if !validSource(r.SourceURL) {
			return nil, fmt.Errorf("Ungültige Quellen-URL")
		}
		for platform, m := range r.Minimum {
			if _, ok := r.Platforms[platform]; !ok {
				return nil, fmt.Errorf("Anforderungen ohne Paket für %s", platform)
			}
			if err := m.validate(); err != nil {
				return nil, err
			}
		}
		g := Game{Minimum: r.Minimum, SourceURL: r.SourceURL, Alias: r.Alias, Name: r.Name, Rules: r.Rules, Requirements: r.Requirements, Cover: imageURI(art, mime), Teams: r.Teams, MinPerTeam: r.MinPerTeam, MaxPerTeam: r.MaxPerTeam, Packages: map[string]Package{}}
		if r.Poster != "" {
			data, err := os.ReadFile(path(r.Poster))
			if err != nil {
				return nil, err
			}
			mime := artworkType(data)
			if len(data) > maxArtwork || mime == "" || mime == "image/svg+xml" {
				return nil, fmt.Errorf("Poster muss PNG, JPEG oder WebP bis 2 MiB sein")
			}
			g.Poster = imageURI(data, mime)
		}
		if r.PropHunt {
			if runtimes["plugins"] == nil {
				mods, err := runtimeLayer(propParts, storage)
				if err != nil {
					return nil, err
				}
				runtimes["plugins"] = &mods
			}
			g.Mods = runtimes["plugins"]
		}
		var shared *Package
		if r.Common != "" {
			p, e := packDir(r.Common)
			if e != nil {
				return nil, e
			}
			shared = &p
		}
		for platform, s := range r.Platforms {
			if platform != "windows" && platform != "linux" && platform != "darwin" && platform != "web" {
				return nil, fmt.Errorf("Unbekannte Plattform: %s", platform)
			}
			if s.Runner == "" {
				s.Runner = "native"
			}
			if (s.Runner != "native" && s.Runner != "web" && s.Runner != "proton" && s.Runner != "mac-wine") || (s.Runner == "mac-wine" && platform != "darwin") || (s.Runner == "proton" && platform != "linux") {
				return nil, fmt.Errorf("Ungültiger Launcher")
			}
			if !fs.ValidPath(s.Entry) || s.Entry == "." || !filepath.IsLocal(filepath.FromSlash(s.Entry)) {
				return nil, fmt.Errorf("Ungültige Startdatei")
			}
			exists := false
			for _, d := range []string{s.Directory, r.Common} {
				if d != "" {
					st, e := os.Stat(filepath.Join(path(d), filepath.FromSlash(s.Entry)))
					if e == nil && st.Mode().IsRegular() {
						exists = true
					}
				}
			}
			if !exists {
				return nil, fmt.Errorf("Startdatei fehlt: %s", s.Entry)
			}
			p := Package{}
			if s.Directory != "" {
				if shared != nil {
					e = filepath.WalkDir(path(s.Directory), func(f string, d fs.DirEntry, e error) error {
						if e != nil || d.IsDir() {
							return e
						}
						rel, e := filepath.Rel(path(s.Directory), f)
						if e != nil {
							return e
						}
						if _, e = os.Stat(filepath.Join(path(r.Common), rel)); e == nil {
							return fmt.Errorf("Doppelte Datei: %s", rel)
						}
						return nil
					})
					if e != nil {
						return nil, e
					}
				}
				p, e = packDir(s.Directory)
				if e != nil {
					return nil, e
				}
			}
			if parts, _ := runtimeFiles(s.Runner); parts != nil {
				if runtimes[s.Runner] == nil {
					layer, err := runtimeLayer(parts, storage)
					if err != nil {
						return nil, err
					}
					runtimes[s.Runner] = &layer
				}
				p.Runtime = runtimes[s.Runner]
			}
			p.Mode = r.Alias
			p.Shared = shared
			p.Entry = s.Entry
			p.Runner = s.Runner
			g.Packages[platform] = p
		}
		g.propRequirements()
		games = append(games, g)
	}
	return games, nil
}
