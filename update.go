package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"golang.org/x/mod/semver"
)

var delivery = "source"

func installMethod(exe, system, build string) (string, bool) {
	if strings.HasPrefix(exe, "/nix/store/") {
		return "Nix", false
	}
	if build != "direct" || exe == "" {
		return "Entwicklungsbuild", false
	}
	switch system {
	case "linux":
		if strings.HasPrefix(exe, "/usr/") || strings.HasPrefix(exe, "/opt/zockrad/") {
			return "Systempaket", false
		}
	case "darwin":
		if strings.Contains(exe, "/Caskroom/") {
			return "Homebrew", false
		}
		for _, prefix := range []string{"/opt/homebrew", "/usr/local", os.Getenv("HOMEBREW_PREFIX")} {
			if prefix == "" {
				continue
			}
			for _, name := range []string{"zockrad", "zockrad@alpha"} {
				if _, err := os.Stat(filepath.Join(prefix, "Caskroom", name)); err == nil {
					return "Homebrew", false
				}
			}
		}
		if !strings.HasSuffix(exe, "/Zockrad.app/Contents/MacOS/zockrad") || strings.HasPrefix(exe, "/Volumes/") || strings.Contains(exe, "/AppTranslocation/") {
			return "Zockrad.app zuerst in Programme kopieren", false
		}
		return "macOS-App", true
	case "windows":
		if _, err := os.Stat(filepath.Join(filepath.Dir(exe), "Uninstall.exe")); err == nil {
			return "Windows-Installation", true
		}
	}
	return "Portabel", true
}

type updateState struct {
	Version, Method, Channel, Mode, Latest, Status, Error string
	Enabled, Busy, Ready                                  bool
}
type updater struct {
	cancel                  context.CancelFunc
	mu                      sync.Mutex
	state                   updateState
	exe, settings, download string
	original                os.FileInfo
	release                 releaseFile
}

func (a *App) updateRoutes(mux *http.ServeMux) {
	if a.desktop == nil || a.client == nil {
		return
	}
	exe, _ := os.Executable()
	info, err := os.Stat(exe)
	method, allowed := installMethod(exe, runtime.GOOS, delivery)
	channel := releaseChannel(version)
	u := &updater{exe: exe, original: info, settings: filepath.Join(a.client.cache, "updates.json"),
		state: updateState{Method: method, Channel: channel, Version: version, Enabled: allowed && err == nil && channel != "", Mode: "notify"}}
	var mode string
	if b, err := os.ReadFile(u.settings); err == nil && json.Unmarshal(b, &mode) == nil && mode == "off" {
		u.state.Mode = mode
	}
	mux.HandleFunc("GET /updates", func(w http.ResponseWriter, r *http.Request) {
		u.mu.Lock()
		defer u.mu.Unlock()
		respond(w, u.state, nil)
	})
	mux.HandleFunc("POST /updates", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Op string }
		if err := readBody(w, r, &in); err != nil {
			respond(w, nil, err)
			return
		}
		u.mu.Lock()
		defer u.mu.Unlock()
		err := u.action(a, in.Op)
		respond(w, u.state, err)
		if err == nil && in.Op == "install" {
			go a.stop()
		}
	})
	if u.state.Enabled {
		go u.watch(a.desktop)
	}
}

func (u *updater) watch(ctx context.Context) {
	ticker := time.NewTicker(6 * time.Hour)
	defer ticker.Stop()
	for {
		u.mu.Lock()
		if u.state.Mode != "off" && !u.state.Busy && !u.state.Ready {
			u.begin(ctx, false)
		}
		u.mu.Unlock()
		select {
		case <-ticker.C:
		case <-ctx.Done():
			u.mu.Lock()
			if u.download != "" {
				os.Remove(u.download)
			}
			u.mu.Unlock()
			return
		}
	}
}

// Caller holds u.mu. The network operations never hold the UI lock.
func (u *updater) begin(ctx context.Context, download bool) {
	ctx, cancel := context.WithCancel(ctx)
	u.cancel = cancel
	s := &u.state
	s.Busy = true
	s.Error = ""
	s.Status = "Suche nach Updates …"
	if download {
		s.Status = "Paket wird geladen und geprüft …"
	}
	release, channel := u.release, s.Channel
	go func() {
		defer cancel()
		var path string
		var err error
		if download {
			path, err = release.download(ctx, "")
		} else {
			release, err = latestRelease(ctx, channel)
		}
		u.mu.Lock()
		defer u.mu.Unlock()
		s.Busy = false
		u.cancel = nil
		s.Status = ""
		if ctx.Err() != nil {
			if path != "" {
				os.Remove(path)
			}
			return
		}
		if err != nil {
			s.Error = err.Error()
			return
		}
		if download {
			u.download = path
			s.Ready = true
			s.Status = "Signatur und Prüfsumme bestätigt."
		} else if semver.Compare("v"+release.Version, "v"+s.Version) > 0 {
			u.release = release
			s.Latest = release.Version
		} else {
			s.Latest = ""
			s.Status = "Du bist auf dem neuesten Stand."
		}
	}()
}
func (u *updater) action(a *App, op string) error {
	s := &u.state
	if op == "cancel" && u.cancel != nil {
		u.cancel()
		return nil
	}
	if !s.Enabled || s.Busy {
		return errors.New("Updates derzeit nicht verfügbar")
	}
	switch op {
	case "notify", "off":
		if err := saveJSON(u.settings, op); err != nil {
			return err
		}
		s.Mode = op
		return nil
	case "check":
		if !s.Ready {
			u.begin(a.desktop, false)
			return nil
		}
	case "download":
		if s.Latest != "" && !s.Ready {
			u.begin(a.desktop, true)
			return nil
		}
	case "install":
		if s.Ready {
			host, busy := a.updateActivity()
			if busy {
				return errors.New("Bitte zuerst Runde, Spiele, Server, virtuelles LAN und Bibliotheksaktionen beenden.")
			}
			if err := installRelease(u.release, u.download, u.exe, u.original, host); err != nil {
				os.Remove(u.download)
				s.Ready = false
				s.Status = ""
				return err
			}
			s.Busy = true
			s.Status = "Neustart …"
			return nil
		}
	}
	return errors.New("Ungültige Updateaktion")
}

func (a *App) updateActivity() (bool, bool) {
	a.mu.Lock()
	h := a.host
	a.mu.Unlock()
	if h != nil {
		h.mu.Lock()
		busy := h.match != nil || h.preparing || (h.E.Phase != "lobby" && h.E.Phase != "finished")
		h.mu.Unlock()
		if busy {
			return true, true
		}
	}
	f := a.free.view()
	a.overlay.mu.Lock()
	connected := a.overlay.conn != nil
	a.overlay.mu.Unlock()
	c := a.client
	if connected || f.Client || f.Server || !c.disk.TryLock() {
		return h != nil, true
	}
	defer c.disk.Unlock()
	return h != nil, len(c.running) > 0 || c.operation.Load() != nil
}
