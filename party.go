package main

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

type resultRound struct {
	Round, Team, Points int
	Alias               string
	Players             []string
	Duration            int64
}
type readiness struct {
	Route                               string
	At, Free, CacheFree, Speed, Latency int64
	Version, Platform                   string
	Fit                                 map[string]string
	Games                               map[string]Status
	Virtual, Remote                     bool
}

func (h *Host) ready(alias string) bool {
	for _, p := range h.E.Players {
		if p.Benched {
			continue
		}
		r := h.reports[p.ID]
		s := r.Games[alias]
		if now()-r.At > 15000 || s.Total <= 0 || s.Have != s.Total || s.Error != "" || r.Fit[alias] != pass || r.Free == 0 || r.CacheFree == 0 || len(s.Missing) > 0 || !s.Ready && r.Free >= 0 && s.Unpacked > r.Free || h.E.Seen[alias] && !s.Ready {
			return false
		}
	}
	return true
}
func proof(secret, challenge string) string {
	m := hmac.New(sha256.New, []byte(secret))
	m.Write([]byte("zockrad/reconnect/" + challenge))
	return hex.EncodeToString(m.Sum(nil))
}
func (h *Host) partyRoutes(m *http.ServeMux) {
	m.HandleFunc("POST /presence", func(w http.ResponseWriter, r *http.Request) {
		var in readiness
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 128<<10)).Decode(&in); err != nil {
			respond(w, nil, err)
			return
		}
		h.mu.Lock()
		defer h.mu.Unlock()
		id := h.E.Credentials[strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")]
		if id == "" {
			http.Error(w, "", 403)
			return
		}
		if h.reports == nil {
			h.reports = map[string]readiness{}
		}
		in.Remote = r.ProtoMajor == 3
		if !in.Remote || (in.Route != "public" && in.Route != "participant" && in.Route != "direct") {
			in.Route = ""
		}
		in.At = now()
		h.reports[id] = in
		respond(w, h.E.Phase, nil)
	})
	m.HandleFunc("GET /resume", func(w http.ResponseWriter, r *http.Request) {
		h.mu.Lock()
		defer h.mu.Unlock()
		q := r.URL.Query()
		for secret, id := range h.E.Credentials {
			if id == q.Get("id") && len(q.Get("nonce")) == 48 {
				respond(w, proof(secret, q.Get("nonce")), nil)
				return
			}
		}
		http.Error(w, "", 403)
	})
}
func (l Link) matches(host string) bool {
	nonce := token()
	var sig string
	return call("GET", host+"/resume?id="+l.ID+"&nonce="+nonce, "", nil, &sig) == nil && sig == proof(l.Credential, nonce)
}
func (c *Client) relocate(l Link) {
	for _, d := range discover() {
		if d.ID != l.Event {
			continue
		}
		host, err := normalizeHost(d.Address)
		if err != nil || host == l.Host {
			continue
		}
		if !l.matches(host) {
			continue
		}
		c.mu.Lock()
		if c.link == l {
			l.Host = host
			if saveJSON(filepath.Join(c.cache, "identity.json"), l) == nil {
				c.link = l
				internetEvents.disconnect()
			}
		}
		c.mu.Unlock()
		return
	}
}
func space(path string) int64 {
	for {
		if n := diskFree(path); n >= 0 {
			return n
		}
		parent := filepath.Dir(path)
		if parent == path {
			return -1
		}
		path = parent
	}
}
func (a *App) reportLoop(ctx context.Context) {
	c := a.client
	t := time.NewTicker(3 * time.Second)
	defer t.Stop()
	var games, blocks string
	var last int64
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		l := c.connection()
		a.mu.Lock()
		host := a.host
		a.mu.Unlock()
		if host != nil {
			host.mu.Lock()
			playing := host.E.Phase == "match"
			host.mu.Unlock()
			c.limitMatch(playing)
		}
		if l.ID == "" {
			continue
		}
		var v View
		start := now()
		if call("GET", l.Host+"/event?platform="+runtime.GOOS, "", nil, &v) != nil || v.ID != l.Event {
			if now()-last > 15000 {
				last = now()
				c.relocate(l)
			}
			continue
		}
		if c.disk.TryLock() {
			games, blocks = c.gamesDir(), c.blocksDir()
			c.disk.Unlock()
		}
		r := readiness{Version: version, Platform: runtime.GOOS, Latency: now() - start, Fit: map[string]string{}, Games: map[string]Status{}, Free: -1, CacheFree: -1}
		if games != "" {
			r.Free = space(games)
			r.CacheFree = space(blocks)
		}
		if a.overlay.mu.TryLock() {
			r.Virtual = a.overlay.state.Active
			a.overlay.mu.Unlock()
		}
		if isRemote(l.Host) {
			if route := internetEvents.route(); route != nil {
				r.Route = route.Kind
			}
		}
		hardware := c.hardware.Load()
		c.mu.RLock()
		for _, g := range v.Games {
			if hardware != nil {
				r.Fit[g.Alias] = assess(g, *hardware).State
			}
			s := c.status[g.Alias]
			if s.Error != "" {
				s.Error = "Fehler"
			}
			r.Games[g.Alias] = s
		}
		c.mu.RUnlock()
		r.Speed = c.meter.rate.Load()
		var phase string
		if call("POST", l.Host+"/presence", l.Credential, r, &phase) == nil {
			c.limitMatch(phase == "match")
		}
	}
}

func (h *Host) undo() error {
	path := filepath.Join(h.dir, "undo.json")
	b, err := os.ReadFile(path)
	var prev Event
	if err != nil || json.Unmarshal(b, &prev) != nil || prev.ID != h.E.ID || prev.Revision+1 != h.E.Revision || h.match != nil || prev.Phase == "spin" {
		return errors.New("Keine rückgängig machbare Aktion oder Server aktiv")
	}
	// Never conceal data that has already been revealed.
	for alias := range h.E.Seen {
		if !prev.Seen[alias] {
			return errors.New("Aufdeckungen bleiben sichtbar")
		}
	}
	return h.transaction(func() error { prev.Revision = h.E.Revision; h.E = prev; return nil })
}
