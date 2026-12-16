package main

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
)

// A local session owns its processes, never the scored match or event view.
type freeView struct {
	Key, Name, ClientStatus, ServerStatus string
	Client, Server, Ready                 bool
}
type freeSession struct {
	mu sync.Mutex
	freeView
	client, server *trial
}
type trial struct {
	cancel context.CancelFunc
	done   chan struct{}
}
type freeRequest struct{ Op, Alias, ID, Map string }

func (r *freeSession) view() freeView {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.freeView
}
func (r *freeSession) stop() {
	if r.client != nil {
		r.client.cancel()
		r.ClientStatus = "Spiel wird beendet …"
	}
	if r.server != nil {
		r.server.cancel()
		r.Ready = false
		r.ServerStatus = "Server wird beendet …"
	}
}
func (r *freeSession) shutdown() {
	r.mu.Lock()
	r.stop()
	jobs := []*trial{r.client, r.server}
	r.mu.Unlock()
	for _, t := range jobs {
		if t != nil {
			<-t.done
		}
	}
}
func (a *App) freeHandler(w http.ResponseWriter, req *http.Request) {
	var in freeRequest
	err := readBody(w, req, &in)
	if err == nil {
		err = a.freeAction(in)
	}
	respond(w, true, err)
}

func (a *App) freeAction(in freeRequest) error {
	r := &a.free
	if in.Op == "stop" {
		r.mu.Lock()
		defer r.mu.Unlock()
		r.stop()
		return nil
	}
	if in.ID != "" {
		// Library games remain available offline, without a controller connection.
		c := a.client
		c.disk.Lock()
		defer c.disk.Unlock()
		item, ok := c.library.Items[in.ID]
		if !ok || !validID(in.ID) || item.Package.Entry != "cstrike_win64.exe" {
			return errors.New("Kein Serverpaket für dieses Spiel")
		}
		if in.Op == "join" {
			state := r.view()
			if !state.Ready || state.Key != in.ID {
				return errors.New("Server noch nicht bereit")
			}
			return c.startGame(c.connection(), item.Event, item.Alias, item.Package, "+connect", lanAddress()+":27015")
		}
		if in.Op != "server" {
			return errors.New("Unbekannte Serveraktion")
		}
		g := Game{Alias: item.Alias, Name: item.Name, Mods: item.Mods, Packages: map[string]Package{runtime.GOOS: item.Package}}
		return r.start(in.ID, c.cache, c.blocksDir(), g, in)
	}
	// Only the local controller can use unrevealed or unscheduled catalog games.
	a.mu.Lock()
	h := a.host
	a.mu.Unlock()
	if h == nil {
		return errors.New("Nur die Regie kann Spiele aus dem Katalog starten")
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	i := slices.IndexFunc(h.catalog, func(g Game) bool { return g.Alias == in.Alias })
	if i < 0 {
		return errors.New("Spiel nicht im Katalog")
	}
	return r.start("catalog:"+in.Alias, filepath.Join(h.dir, "rehearsal"), h.storage, h.catalog[i], in)
}
func (r *freeSession) start(key, home, storage string, g Game, in freeRequest) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	p, ok := g.Packages[runtime.GOOS]
	if !ok || p.Entry == "" || p.Runner == "web" {
		return errors.New("Kein natives Paket für diesen PC")
	}
	if r.Client || r.Server && (r.Key != key || in.Op != "join" || !r.Ready) {
		return errors.New("Laufende Sitzung zuerst beenden")
	}
	switch in.Op {
	case "server":
		if !g.sourceServer() || !slices.Contains(propMaps, in.Map) {
			return errors.New("Server oder Karte nicht verfügbar")
		}
	case "join":
		if !r.Ready || !r.Server || r.Key != key {
			return errors.New("Server ist noch nicht bereit")
		}
	case "play":
	default:
		return errors.New("Unbekannte Startaktion")
	}
	if !r.Server {
		r.freeView = freeView{Key: key, Name: g.Name}
	}
	ctx, cancel := context.WithCancel(context.Background())
	t := &trial{cancel, make(chan struct{})}
	if in.Op == "server" {
		r.server = t
		r.Server = true
		r.ServerStatus = "Serverdateien werden vorbereitet …"
	} else {
		r.client = t
		r.Client = true
		r.ClientStatus = "Spieldateien werden vorbereitet …"
	}
	go r.runTrial(ctx, t, g, home, storage, in.Op, in.Map)
	return nil
}

func (r *freeSession) runTrial(ctx context.Context, t *trial, g Game, dir, storage, op, level string) {
	defer close(t.done)
	defer t.cancel()
	p := g.Packages[runtime.GOOS]
	var err error
	server := op == "server"
	if server {
		var root string
		root, err = serverFiles(dir, storage, g)
		if err == nil && ctx.Err() == nil {
			address := lanAddress()
			err = runSource(ctx, root, p.Runner, level, "0.0.0.0", g.Mods != nil, func() {
				r.mu.Lock()
				defer r.mu.Unlock()
				if ctx.Err() == nil {
					r.Ready = true
					r.ServerStatus = g.serverMode() + " · " + level + " · " + address + ":27015"
				}
			})
		}
	} else {
		err = trialClient(ctx, dir, storage, p, op == "join", func() {
			r.mu.Lock()
			defer r.mu.Unlock()
			if ctx.Err() == nil {
				r.ClientStatus = "Spiel läuft · " + g.Name
			}
		})
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	status := ""
	if err != nil && ctx.Err() == nil {
		status = err.Error()
	}
	if server {
		r.server = nil
		r.Server = false
		r.Ready = false
		r.ServerStatus = status
	} else {
		r.client = nil
		r.Client = false
		r.ClientStatus = status
	}
}

func trialClient(ctx context.Context, home, storage string, p Package, join bool, started func()) error {
	if !fs.ValidPath(p.Entry) || !filepath.IsLocal(filepath.FromSlash(p.Entry)) || strings.Contains(p.Entry, "\\") {
		return errors.New("Ungültige Startdatei")
	}
	b, err := json.Marshal(p)
	if err != nil {
		return err
	}
	base, err := filepath.Abs(filepath.Join(home, "games"))
	if err != nil {
		return err
	}
	if err = os.MkdirAll(base, 0700); err != nil {
		return err
	}
	dir := filepath.Join(base, hash(b))
	if _, err = os.Stat(dir); os.IsNotExist(err) {
		if err = install(p, storage, dir); err != nil {
			return err
		}
	} else if err != nil {
		return err
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	var args []string
	if join {
		args = []string{"+connect", lanAddress() + ":27015"}
	}
	cmd, err := gameCommand(dir, filepath.Join(dir, filepath.FromSlash(p.Entry)), p, "", args...)
	if err != nil {
		return err
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	configureServer(cmd)
	if err = cmd.Start(); err != nil {
		return err
	}
	started()
	ended := make(chan error, 1)
	go func() { ended <- cmd.Wait() }()
	select {
	case <-ctx.Done():
		killServer(cmd)
		<-ended
		return nil
	case err := <-ended:
		return err
	}
}
