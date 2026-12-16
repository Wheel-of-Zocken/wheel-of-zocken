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
	return compileWithCatalog(recipes, base, storage, nil)
}
func compileWithCatalog(recipes []Recipe, base, storage string, catalog []Game) ([]Game, error) {
	bases := map[string]Game{}
	for _, g := range catalog {
		bases[g.Alias] = g
	}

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
		var extras *Package
		if r.ServerDirectory != "" {
			part, err := packDir(r.ServerDirectory)
			if err != nil {
				return nil, err
			}
			extras = &part
		}
		if r.Base != "" {
			g, ok := bases[r.Base]
			if !ok || !aliasPattern.MatchString(r.Alias) || aliases[r.Alias] || r.Alias == r.Base || r.Name == "" || r.Rules == "" || r.Common != "" || r.Cover != "" || len(r.Platforms) > 0 {
				return nil, fmt.Errorf("Ungültige Variante: %s", r.Alias)
			}
			if r.Profile != nil && r.Profile.Server != nil {
				if err := r.Profile.Server.validate(); err != nil {
					return nil, err
				}
			}
			g.Alias, g.Name, g.Rules, g.Mods = r.Alias, r.Name, r.Rules, extras
			packages := map[string]Package{}
			for platform, p := range g.Packages {
				p.Mode = r.Alias
				p.Profile = r.Profile
				packages[platform] = p
			}
			g.Packages = packages
			aliases[g.Alias] = true
			bases[g.Alias] = g
			games = append(games, g)
			continue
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
		g.Mods = extras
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
			profile := s.Profile
			if profile == nil {
				profile = r.Profile
			}
			checkEntry := func(name string, dirs ...string) error {
				if !validEntry(name) {
					return fmt.Errorf("Ungültige Startdatei: %s", name)
				}
				for _, dir := range dirs {
					if dir == "" {
						continue
					}
					st, err := os.Stat(filepath.Join(path(dir), filepath.FromSlash(name)))
					if err == nil && st.Mode().IsRegular() {
						return nil
					}
				}
				return fmt.Errorf("Startdatei fehlt: %s", name)
			}
			if err := checkEntry(s.Entry, s.Directory, r.Common); err != nil {
				return nil, err
			}
			if profile != nil && profile.Server != nil {
				if err := profile.Server.validate(); err != nil {
					return nil, err
				}
				if err := checkEntry(profile.Server.Entry, s.Directory, r.Common, r.ServerDirectory); err != nil {
					return nil, err
				}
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
			p.Profile = profile
			p.Mode = r.Alias
			p.Shared = shared
			p.Entry = s.Entry
			p.Runner = s.Runner
			g.Packages[platform] = p
		}
		bases[g.Alias] = g
		games = append(games, g)
	}
	return games, nil
}
