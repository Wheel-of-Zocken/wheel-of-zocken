package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

func candidates(path string) ([]string, error) {
	var found []string
	if !filepath.IsAbs(path) {
		return nil, errors.New("Absoluten Ordnerpfad angeben")
	}
	err := filepath.WalkDir(path, func(file string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || d.Type()&os.ModeSymlink != 0 {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		ext := strings.ToLower(filepath.Ext(file))
		if info.Mode().IsRegular() && (ext == ".exe" || ext == ".sh" || ext == ".bat" || info.Mode()&0111 != 0) {
			rel, err := filepath.Rel(path, file)
			if err != nil {
				return err
			}
			found = append(found, filepath.ToSlash(rel))
			if len(found) == 200 {
				return fs.SkipAll
			}
		}
		return nil
	})
	return found, err
}

func (a *App) studio(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	h := a.host
	a.mu.Unlock()
	if h == nil {
		http.Error(w, "", 403)
		return
	}
	var in struct{ Path, AppID string }
	if err := readBody(w, r, &in); err != nil {
		respond(w, nil, err)
		return
	}
	if in.AppID == "" {
		list, err := candidates(in.Path)
		respond(w, list, err)
		return
	}
	id, err := strconv.ParseUint(in.AppID, 10, 32)
	if err != nil || id == 0 {
		respond(w, nil, errors.New("Steam-App-ID erforderlich"))
		return
	}
	url := fmt.Sprintf("https://store.steampowered.com/api/appdetails?appids=%d&l=german", id)
	req, _ := http.NewRequestWithContext(r.Context(), "GET", url, nil)
	res, err := httpc.Do(req)
	if err != nil {
		respond(w, nil, err)
		return
	}
	defer res.Body.Close()
	var apps map[string]struct {
		Success bool
		Data    struct {
			Name string
			PC   struct{ Minimum string } `json:"pc_requirements"`
		}
	}
	if json.NewDecoder(io.LimitReader(res.Body, 4<<20)).Decode(&apps) != nil || !apps[in.AppID].Success {
		respond(w, nil, errors.New("Keine Shopdaten gefunden"))
		return
	}
	data := apps[in.AppID].Data
	artDir := filepath.Join(h.dir, "artwork", in.AppID)
	out := map[string]string{"Name": data.Name, "Requirements": strings.Join(strings.Fields(regexp.MustCompile("<[^>]+>").ReplaceAllString(data.PC.Minimum, " ")), " "), "SourceURL": fmt.Sprintf("https://store.steampowered.com/app/%d/", id)}
	for key, file := range map[string]string{"Cover": "header.jpg", "Poster": "library_600x900.jpg"} {
		req, _ := http.NewRequestWithContext(r.Context(), "GET", fmt.Sprintf("https://shared.fastly.steamstatic.com/store_item_assets/steam/apps/%d/%s", id, file), nil)
		art, err := httpc.Do(req)
		if err != nil {
			continue
		}
		path := filepath.Join(artDir, file)
		if art.StatusCode == 200 && storeArtwork(path, art.Body) == nil {
			out[key] = path
		}
		art.Body.Close()
	}
	respond(w, out, nil)
}

// Browser views hide local paths. Stage dropped files under a private root,
// one file at a time, and retain only the encrypted archive after packaging.
func (a *App) dropFile(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	h := a.host
	a.mu.Unlock()
	if h == nil || a.staging == "" {
		http.Error(w, "", 403)
		return
	}
	q := r.URL.Query()
	if q.Get("begin") == "1" {
		dir, err := os.MkdirTemp(a.staging, "drop-")
		respond(w, dir, err)
		return
	}
	dir := q.Get("dir")
	name := q.Get("name")
	if filepath.Dir(dir) != a.staging || !strings.HasPrefix(filepath.Base(dir), "drop-") || !validEntry(name) || strings.Contains(name, ":") {
		respond(w, nil, errors.New("Ungültiger Dateiname"))
		return
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		respond(w, nil, err)
		return
	}
	defer root.Close()
	file := filepath.FromSlash(name)
	if err = root.MkdirAll(filepath.Dir(file), 0700); err == nil {
		var f *os.File
		f, err = root.OpenFile(file, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err == nil {
			_, err = io.Copy(f, r.Body)
			err = errors.Join(err, f.Close())
		}
	}
	respond(w, true, err)
}
