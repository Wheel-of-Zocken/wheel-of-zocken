package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const port = "47831"

var httpc = &http.Client{Transport: &internetEvents, Timeout: 12 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

func call(method, address, auth string, in, out any) error {
	var body io.Reader
	if in != nil {
		b, e := json.Marshal(in)
		if e != nil {
			return e
		}
		body = strings.NewReader(string(b))
	}
	req, e := http.NewRequest(method, address, body)
	if e != nil {
		return e
	}
	if auth != "" {
		req.Header.Set("Authorization", "Bearer "+auth)
	}
	r, e := httpc.Do(req)
	if e != nil {
		return e
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		var msg struct{ Error string }
		_ = json.NewDecoder(r.Body).Decode(&msg)
		if msg.Error != "" {
			return errors.New(msg.Error)
		}
		return fmt.Errorf("HTTP %s", r.Status)
	}
	if out == nil {
		return nil
	}
	return json.NewDecoder(r.Body).Decode(out)
}
func (h *Host) handler() http.Handler {
	mux := http.NewServeMux()
	h.partyRoutes(mux)
	mux.HandleFunc("POST /sync/lan", h.registerLAN)
	art := func(w http.ResponseWriter, r *http.Request) {
		h.mu.Lock()
		var uri string
		alias := r.PathValue("alias")
		if r.PathValue("event") == h.E.ID && h.E.Seen[alias] {
			for _, g := range h.E.Games {
				if g.Alias == alias {
					uri = g.Cover
					if strings.HasPrefix(r.URL.Path, "/posters/") {
						uri = g.Poster
					}
					break
				}
			}
		}
		h.mu.Unlock()
		meta, data, ok := strings.Cut(uri, ";base64,")
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", strings.TrimPrefix(meta, "data:"))
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		_, _ = io.Copy(w, base64.NewDecoder(base64.StdEncoding, strings.NewReader(data)))
	}
	mux.HandleFunc("GET /covers/{event}/{alias}", art)
	mux.HandleFunc("GET /posters/{event}/{alias}", art)
	mux.HandleFunc("GET /identify", func(w http.ResponseWriter, r *http.Request) {
		h.mu.Lock()
		defer h.mu.Unlock()
		name, _ := os.Hostname()
		respond(w, Controller{ID: h.E.ID, Name: name}, nil)
	})
	mux.HandleFunc("GET /stage", page)
	mux.HandleFunc("GET /ui/", static)
	mux.HandleFunc("GET /event", func(w http.ResponseWriter, r *http.Request) {
		h.mu.Lock()
		defer h.mu.Unlock()
		e := h.advance()
		auth := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if r.URL.Query().Get("known") == h.E.ID+"-"+strconv.Itoa(len(h.E.Seen)) && h.E.Credentials[auth] != "" {
			respond(w, View{ID: h.E.ID}, e)
			return
		}
		// The frequent lobby poll only needs public cards, even when authenticated.
		lobby := r.URL.Query().Get("lobby") == "1"
		id := h.E.Credentials[auth]
		v := h.view(r.URL.Query().Get("platform"), id != "" && !lobby)
		if lobby && id != "" {
			v.Connections = h.lobbyConnections(v)
		}
		if id := r.URL.Query().Get("lan"); id != "" && h.overlay != nil {
			v.LANOffer = h.overlay.offer(id)
		}
		respond(w, v, e)
	})
	mux.HandleFunc("POST /join", func(w http.ResponseWriter, r *http.Request) {
		var a struct {
			Name, Credential string
			LANKey           []byte
		}
		if e := readBody(w, r, &a); e != nil {
			respond(w, nil, e)
			return
		}
		h.mu.Lock()
		defer h.mu.Unlock()
		id, e := h.joinDevice(a.Name, a.Credential, a.LANKey)
		respond(w, id, e)
	})

	return mux
}
func announceBroadcast(ctx context.Context) {
	c, e := net.ListenPacket("udp4", ":"+port)
	if e != nil {
		return
	}
	defer c.Close()
	go func() { <-ctx.Done(); c.Close() }()
	buf := make([]byte, 64)
	for {
		n, addr, e := c.ReadFrom(buf)
		if e != nil {
			return
		}
		if string(buf[:n]) == "WOZ-DISCOVER-1" {
			_, _ = c.WriteTo([]byte("WOZ-HOST-1"), addr)
		}
	}
}
func browseBroadcast() []string {
	c, e := net.ListenUDP("udp4", nil)
	if e != nil {
		return nil
	}
	defer c.Close()
	targets := []net.IP{net.IPv4bcast, net.IPv4(127, 0, 0, 1)}
	addresses, _ := net.InterfaceAddrs()
	for _, addr := range addresses {
		a, ok := addr.(*net.IPNet)
		if !ok || a.IP.To4() == nil || len(a.Mask) != 4 {
			continue
		}
		ip := slices.Clone(a.IP.To4())
		for i := range ip {
			ip[i] |= ^a.Mask[i]
		}
		targets = append(targets, ip)
	}
	for _, ip := range targets {
		_, _ = c.WriteToUDP([]byte("WOZ-DISCOVER-1"), &net.UDPAddr{IP: ip, Port: 47831})
	}
	c.SetReadDeadline(time.Now().Add(700 * time.Millisecond))
	var found []string
	buf := make([]byte, 64)
	for {
		n, a, e := c.ReadFromUDP(buf)
		if e != nil {
			break
		}
		if string(buf[:n]) == "WOZ-HOST-1" && !slices.Contains(found, a.IP.String()) {
			found = append(found, a.IP.String())
		}
	}
	return found
}
func normalizeHost(s string) (string, error) {
	s = strings.TrimSpace(s)
	if !strings.Contains(s, "://") {
		s = "http://" + s
	}
	u, e := url.Parse(s)
	if e != nil || u.Scheme != "http" || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || (u.Path != "" && u.Path != "/") {
		return "", errors.New("LAN-Adresse ungültig")
	}
	if u.Port() == "" {
		u.Host = net.JoinHostPort(u.Hostname(), port)
	}
	return "http://" + u.Host, nil
}

type Link struct {
	Host, Name, Credential, ID, Event string
	LANSecret                         [32]byte
}
type Status struct {
	Unpacked    int64
	Missing     []string
	Have, Total int64
	Ready       bool
	Error       string
}
type Client struct {
	meter           transferMeter
	activeFolder    string
	remotePaired    string
	hardware        atomic.Pointer[Hardware]
	cancelled       atomic.Bool
	operation       atomic.Pointer[operationProgress]
	disk            sync.Mutex
	library         librarySettings
	running         map[string]bool
	internet        *preshare
	mu              sync.RWMutex
	link            Link
	cache           string
	status          map[string]Status
	verified        map[string]bool
	blockMu         sync.RWMutex
	catalogRevision string
	gameURLs        map[string]string
}

func layers(p Package) []Package {
	var out []Package
	if p.Shared != nil {
		out = append(out, *p.Shared)
	}
	if p.Runtime != nil {
		out = append(out, *p.Runtime)
	}
	return append(out, p)
}
func (c *Client) dir(v View, p Package) string {
	b, _ := json.Marshal(p)
	return filepath.Join(c.gamesDir(), hash([]byte(v.ID+hash(b))))
}
func (c *Client) set(alias string, s Status) { c.mu.Lock(); defer c.mu.Unlock(); c.status[alias] = s }

var errPendingBlock = errors.New("Block wird synchronisiert")

var downloadBuffers = sync.Pool{New: func() any { b := make([]byte, chunkSize+65); return &b }}

func (c *Client) fetch(id string) error {
	if !validID(id) {
		return errors.New("Ungültige Block-ID")
	}
	c.blockMu.RLock()
	verified := c.verified[id]
	c.blockMu.RUnlock()
	if verified {
		return nil
	}
	path := filepath.Join(c.blocksDir(), id)
	buf := downloadBuffers.Get().(*[]byte)
	defer downloadBuffers.Put(buf)
	// Cache hits use the same bounded buffers as incoming blocks.
	if f, err := os.Open(path); err == nil {
		n, readErr := io.ReadFull(f, *buf)
		f.Close()
		if readErr == io.ErrUnexpectedEOF && hash((*buf)[:n]) == id {
			c.blockMu.Lock()
			c.verified[id] = true
			c.blockMu.Unlock()
			return nil
		}
	}
	if c.internet != nil {
		found, e := c.internet.importBlock(id, path, *buf)
		if e != nil {
			return e
		}
		if found {
			if st, e := os.Stat(path); e == nil {
				c.meter.disk.Add(st.Size())
			}
			c.blockMu.Lock()
			c.verified[id] = true
			c.blockMu.Unlock()
			return nil
		}
	}
	return errPendingBlock
}
func (c *Client) syncLoop(ctx context.Context) {
	for ctx.Err() == nil {
		c.syncOnce()
		select {
		case <-ctx.Done():
			return
		case <-time.After(2 * time.Second):
		}
	}
}

// Keep prior enrollments local. Scope credentials to both controller and
// event so that another host cannot request an old credential by copying an ID.
func (c *Client) eventLinkFile(host, event string) string {
	return filepath.Join(c.cache, "enrollments", hash([]byte(host+"\x00"+event))+".json")
}
func (c *Client) savedLink(host, event string) Link {
	var l Link
	b, err := os.ReadFile(c.eventLinkFile(host, event))
	if err == nil && json.Unmarshal(b, &l) == nil && l.Host == host && l.Event == event {
		return l
	}
	return Link{}
}
func (c *Client) connection() Link { c.mu.RLock(); defer c.mu.RUnlock(); return c.link }
func (c *Client) syncOnce() {
	l := c.connection()
	if l.ID == "" {
		return
	}
	// A disconnected controller must not delay local library actions.
	c.disk.Lock()
	known := c.catalogRevision
	c.disk.Unlock()
	var v View
	if call("GET", l.Host+"/event?platform="+runtime.GOOS+"&known="+known, l.Credential, nil, &v) != nil || v.ID != l.Event {
		return
	}
	c.disk.Lock()
	defer c.disk.Unlock()
	if l != c.connection() || known != c.catalogRevision {
		return
	}
	syncErr := c.connectLAN(l, runtime.GOOS, v.Games)
	if len(v.Games) == 0 {
		return
	}
	complete := true
	c.internet.mu.Lock()
	priority := c.internet.settings.Limits.Priority
	explicit := priority != ""
	c.internet.mu.Unlock()
	if priority == "" {
		priority = v.Selected
	}
	var saved int64
	unique := map[string]bool{}
	for _, card := range v.Games {
		for _, part := range layers(card.Packages["local"]) {
			if len(part.Chunks) > 0 {
				key := part.Chunks[0]
				if unique[key] {
					saved += part.Bytes
				}
				unique[key] = true
			}
		}
	}
	c.meter.saved.Store(saved)
	seen := 0
	for i, g := range v.Games {
		if g.Alias == priority {
			v.Games[0], v.Games[i] = v.Games[i], v.Games[0]
			break
		}
	}
	for _, g := range v.Games {
		if g.Name != "" {
			seen++
		}
		p, ok := g.Packages["local"]
		if !ok {
			c.set(g.Alias, Status{Error: "Kein Paket für " + runtime.GOOS})
			continue
		}
		var ids []string
		s := Status{}
		parts := layers(p)
		if g.Mods != nil {
			parts = append(parts, *g.Mods)
		}
		for _, part := range parts {
			ids = append(ids, part.Chunks...)
			s.Total += part.Bytes
			s.Unpacked += part.Unpacked
		}
		if explicit && g.Alias == priority {
			c.internet.boost(c.activeFolder, ids)
		}
		rand.Shuffle(len(ids), func(i, j int) { ids[i], ids[j] = ids[j], ids[i] })
		type result struct {
			bytes int64
			err   error
		}
		jobs := make(chan string)
		results := make(chan result)
		var workers sync.WaitGroup
		for range min(4, len(ids)) {
			workers.Add(1)
			go func() {
				defer workers.Done()
				for id := range jobs {
					err := c.fetch(id)
					if errors.Is(err, errPendingBlock) {
						results <- result{err: syncErr}
						continue
					}
					var size int64
					if err == nil {
						var st os.FileInfo
						st, err = os.Stat(filepath.Join(c.blocksDir(), id))
						if err == nil {
							size = st.Size()
						} else {
							c.blockMu.Lock()
							delete(c.verified, id)
							c.blockMu.Unlock()
						}
					}
					results <- result{size, err}
				}
			}()
		}
		go func() {
			for _, id := range ids {
				if c.connection() != l {
					break
				}
				jobs <- id
			}
			close(jobs)
			workers.Wait()
			close(results)
		}()
		// Do not reset the progress bar on each Syncthing rescan.
		c.mu.RLock()
		shown := c.status[g.Alias].Have
		c.mu.RUnlock()
		for result := range results {
			if result.err != nil {
				s.Error = result.err.Error()
			}
			s.Have += result.bytes
			if s.Have > shown {
				c.set(g.Alias, s)
				shown = s.Have
			}
		}
		if c.connection() != l {
			return
		}
		if s.Have < s.Total {
			c.blockMu.RLock()
			for _, dep := range []struct {
				name string
				pkg  *Package
			}{{"Basis", p.Shared}, {"Laufzeit", p.Runtime}, {"Server", g.Mods}} {
				if dep.pkg != nil && slices.ContainsFunc(dep.pkg.Chunks, func(id string) bool { return !c.verified[id] }) {
					s.Missing = append(s.Missing, dep.name)
				}
			}
			c.blockMu.RUnlock()
		}
		if s.Have == s.Total && p.Entry != "" {
			target := c.dir(v, p)
			if err := c.remember(v.ID, g, p); err != nil {
				s.Error = err.Error()
			} else if _, err := os.Stat(target); os.IsNotExist(err) {
				err = os.MkdirAll(filepath.Dir(target), 0700)
				if err == nil {
					trace := newTrace(g.Alias)
					trace.bytes = &c.meter.disk
					c.meter.extraction.Store(trace)
					err = installWithExtra(context.Background(), trace, p, c.blocksDir(), target, nil)
					c.meter.extraction.Store(nil)
				}
				if err != nil {
					s.Error = err.Error()
				}
			} else if _, err := os.Stat(filepath.Join(target, filepath.FromSlash(p.Entry))); err != nil {
				s.Error = "Startdatei fehlt · Bitte in der Bibliothek reparieren"
			}
			s.Ready = s.Error == ""
		}
		if s.Error != "" || s.Have != s.Total {
			complete = false
			if s.Error != "" && p.Entry != "" {
				c.blockMu.Lock()
				for _, id := range ids {
					delete(c.verified, id)
				}
				c.blockMu.Unlock()
			}
		}
		c.set(g.Alias, s)
	}
	if complete {
		c.catalogRevision = v.ID + "-" + strconv.Itoa(seen)
	}
}
