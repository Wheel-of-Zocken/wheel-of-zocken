package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"sync"
	"sync/atomic"
	"time"
)

// Only numeric operation identifiers and timings are exported. No URLs, payloads or error strings.
type diagnostic struct {
	Time                   int64
	Action, Millis, Status int
}
type preferences struct {
	Language, Tab                           string
	Seen, Library, Collapsed, Notifications bool
}

var trayAction atomic.Pointer[string]
var trayProgress atomic.Pointer[int]
var englishTray atomic.Bool

func queueTray(action string) { trayAction.Store(&action) }
func takeTray() string {
	if a := trayAction.Swap(nil); a != nil {
		return *a
	}
	return ""
}
func trayText(de, en string) string {
	if englishTray.Load() {
		return en
	}
	return de
}
func progressTitle() string {
	s := ""
	if p := trayProgress.Load(); p != nil && *p >= 0 {
		s = " · " + strconv.Itoa(*p) + "%"
	}
	return "Downloads" + s
}

type bounds struct{ X, Y, Width, Height int32 }

func boundsFile() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(profileDir(dir), "window.json")
}
func windowBounds() bounds {
	var b bounds
	data, _ := os.ReadFile(boundsFile())
	if json.Unmarshal(data, &b) != nil || b.Width < 640 || b.Height < 400 || b.Width > 16384 || b.Height > 16384 {
		return bounds{Width: 1220, Height: 800}
	}
	return b
}
func rememberBounds(b bounds) {
	if file := boundsFile(); file != "" && b.Width >= 640 && b.Height >= 400 {
		_ = saveJSON(file, b)
	}
}

func (a *App) preferenceRoutes(mux *http.ServeMux) {
	var mu, picker sync.Mutex
	file := filepath.Join(a.client.cache, "desktop.json")
	mux.HandleFunc("GET /preferences", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		var p preferences
		if b, e := os.ReadFile(file); e == nil {
			_ = json.Unmarshal(b, &p)
		}
		respond(w, p, nil)
	})
	mux.HandleFunc("POST /preferences", func(w http.ResponseWriter, r *http.Request) {
		var p preferences
		err := readBody(w, r, &p)
		if p.Tab != "players" && p.Tab != "desk" {
			p.Tab = ""
		}
		if err == nil && p.Language != "" && p.Language != "en" && p.Language != "de" {
			err = errors.New("Invalid language")
		}
		mu.Lock()
		defer mu.Unlock()
		if err == nil {
			err = saveJSON(file, p)
		}
		respond(w, true, err)
	})
	mux.HandleFunc("POST /desktop", func(w http.ResponseWriter, r *http.Request) {
		if a.desktop == nil {
			http.NotFound(w, r)
			return
		}
		var in struct {
			Op, Phase        string
			Enabled, English bool
			Percent          int
			Log              []diagnostic
		}
		if err := readBody(w, r, &in); err != nil {
			respond(w, nil, err)
			return
		}
		var out any = true
		var err error
		switch in.Op {
		case "status":
			englishTray.Store(in.English)
			if in.Percent > 100 {
				in.Percent = -1
			}
			progress := in.Percent
			trayProgress.Store(&progress)
		case "export":
			dir := filepath.Join(a.client.cache, "diagnostics")
			if err = os.MkdirAll(dir, 0700); err == nil {
				var f *os.File
				f, err = os.CreateTemp(dir, "zockrad-*.json")
				if err == nil {
					err = json.NewEncoder(f).Encode(map[string]any{"system": runtime.GOOS, "arch": runtime.GOARCH, "version": version, "requests": in.Log})
					if e := f.Close(); err == nil {
						err = e
					}
					out = f.Name()
					if err == nil {
						_ = openDirectory(dir)
					}
				}
			}
		case "startup":
			out, err = loginItem(nil)
		case "setStartup":
			out, err = loginItem(&in.Enabled)
		case "folder", "file":
			if !picker.TryLock() {
				respond(w, nil, errors.New("Dialog already open"))
				return
			}
			defer picker.Unlock()
			out, err = pickPath(r.Context(), in.Op == "folder")
		case "notify":
			title := map[string]string{"brief": trayText("Spiel enthüllt", "Game revealed"), "match": trayText("Match läuft", "Match started"), "winner": trayText("Siegerehrung", "Round results"), "ready": trayText("Downloads abgeschlossen", "Downloads complete")}[in.Phase]
			if title == "" {
				respond(w, nil, errors.New("Invalid notification"))
				return
			}
			ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
			defer cancel()
			err = notifyDesktop(ctx, title)
		default:
			err = errors.New("Invalid desktop action")
		}
		respond(w, out, err)
	})
}
