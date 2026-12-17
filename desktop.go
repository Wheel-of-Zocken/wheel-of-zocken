package main

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"sync"
)

const windowTitle = "Zockrad"

var stageURL = "http://127.0.0.1:" + port + "/stage"

// The projector gets its own UI process with access only to the public event page.
// It never initializes another client, transfer engine or controller.
type projector struct {
	mu      sync.Mutex
	running bool
}

func (p *projector) open(ctx context.Context) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.running {
		return errors.New("Beamerfenster ist bereits geöffnet")
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	cmd := exec.CommandContext(ctx, exe, "-projector")
	cmd.Env = append(os.Environ(), "ZOCKRAD_STAGE_LANGUAGE="+trayText("de", "en"))
	if err = cmd.Start(); err != nil {
		return err
	}
	p.running = true
	go func() {
		_ = cmd.Wait()
		p.mu.Lock()
		p.running = false
		p.mu.Unlock()
	}()
	return nil
}

func (a *App) desktopRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /projector", func(w http.ResponseWriter, r *http.Request) {
		a.mu.Lock()
		active := a.host != nil && !a.planning && a.desktop != nil
		a.mu.Unlock()
		if !active {
			http.Error(w, "Keine lokale Regie", 403)
			return
		}
		respond(w, true, a.projector.open(a.desktop))
	})
	mux.HandleFunc("POST /external", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ URL string }
		err := readBody(w, r, &in)
		if err == nil {
			u, e := url.Parse(in.URL)
			if e != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || a.desktop == nil {
				err = errors.New("Ungültiger Link")
			} else {
				err = browser(u.String())
			}
		}
		respond(w, true, err)
	})
}
