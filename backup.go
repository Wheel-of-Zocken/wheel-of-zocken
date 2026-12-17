package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// Event snapshots contain bearer credentials and decryption keys. Only the
// local controller can create or import them. Never put these in a sync share.
func (a *App) backup(w http.ResponseWriter, r *http.Request) {
	var in struct{ Op, Path string }
	if err := readBody(w, r, &in); err != nil {
		respond(w, nil, err)
		return
	}
	a.mu.Lock()
	h := a.host
	a.mu.Unlock()
	if h == nil || !filepath.IsAbs(in.Path) {
		respond(w, nil, errors.New("Regie und absoluter Ordnerpfad erforderlich"))
		return
	}
	out, err := h.archive(in.Op, in.Path)
	respond(w, out, err)
}
func (h *Host) archive(op, path string) (string, error) {
	h.mu.Lock()
	if h.preparing || h.match != nil || op == "restore" && (!h.editable() || len(h.E.Games) > 0) {
		h.mu.Unlock()
		return "", errors.New("Nur in eine leere Lobby übernehmen. Laufende Server und Importe zuerst beenden.")
	}
	data, err := json.Marshal(h.E)
	from, to := h.storage, filepath.Join(path, "blocks")
	if op == "restore" {
		h.preparing = true
		from, to = to, from
	}
	h.mu.Unlock()
	if err != nil {
		return "", err
	}
	var e Event
	switch op {
	case "export":
		path, err = os.MkdirTemp(path, "Zockrad-")
		if err != nil {
			return "", err
		}
		to = filepath.Join(path, "blocks")
		defer func() {
			if err != nil {
				os.RemoveAll(path)
			}
		}()
	case "restore":
		defer func() { h.mu.Lock(); h.preparing = false; h.mu.Unlock() }()
		data, err = os.ReadFile(filepath.Join(path, "event.json"))
		if err != nil {
			return "", err
		}
	default:
		return "", errors.New("Unbekannte Aktion")
	}
	if err = json.Unmarshal(data, &e); err != nil {
		return "", err
	}
	if len(e.ID) != 48 || e.Seen == nil || e.Credentials == nil || e.Round < 1 {
		return "", errors.New("Ungültiges Event")
	}
	found := false
	ids := map[string]bool{}
	for _, g := range e.Games {
		if !aliasPattern.MatchString(g.Alias) || g.Teams < 1 || g.Teams > 32 {
			return "", errors.New("Ungültiges Spiel")
		}
		found = found || e.Selected == g.Alias
		for _, p := range g.Packages {
			parts := layers(p)
			if g.Mods != nil {
				parts = append(parts, *g.Mods)
			}
			for _, part := range parts {
				for _, id := range part.Chunks {
					ids[id] = true
				}
			}
		}
	}
	if !found && e.Phase != "lobby" && e.Phase != "finished" {
		return "", errors.New("Aktuelle Runde fehlt")
	}
	for id := range ids {
		if !validID(id) {
			return "", errors.New("Ungültige Block-ID")
		}
		var f *os.File
		f, err = os.Open(filepath.Join(from, id))
		if err != nil {
			return "", err
		}
		var b []byte
		b, err = io.ReadAll(io.LimitReader(f, chunkSize+65))
		f.Close()
		if err != nil || hash(b) != id {
			err = fmt.Errorf("Beschädigter Block %s", id)
			return "", err
		}
		err = atomicFile(filepath.Join(to, id), func(dst *os.File) error { _, err := dst.Write(b); return err })
		if err != nil {
			return "", err
		}
	}
	if op == "export" {
		err = saveJSON(filepath.Join(path, "event.json"), e)
		return path, err
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if err = saveJSON(filepath.Join(h.dir, "event.json"), e); err != nil {
		return "", err
	}
	h.E = e
	h.catalog = mergeGames(h.catalog, e.Games)
	h.archives = map[string]*lanArchive{}
	h.reports = nil
	return "Event übernommen · " + strings.ToUpper(e.ID[:6]), nil
}
