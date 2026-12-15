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
	"time"
)

const port = "47831"

type peer struct {
	URL  string
	Seen time.Time
}

var httpc = &http.Client{Timeout: 12 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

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
func serveBlocks(root string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if !validID(id) {
			http.NotFound(w, r)
			return
		}
		http.ServeFile(w, r, filepath.Join(root, id))
	}
}
func (h *Host) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /blocks/{id}", serveBlocks(h.storage))
	mux.HandleFunc("GET /covers/{event}/{alias}", func(w http.ResponseWriter, r *http.Request) {
		h.mu.Lock()
		var uri string
		alias := r.PathValue("alias")
		if r.PathValue("event") == h.E.ID && h.E.Seen[alias] {
			for _, g := range h.E.Games {
				if g.Alias == alias {
					uri = g.Cover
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
	})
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
		respond(w, h.view(r.URL.Query().Get("platform"), h.E.Credentials[auth] != ""), e)
	})
	mux.HandleFunc("POST /join", func(w http.ResponseWriter, r *http.Request) {
		var a struct{ Name, Credential string }
		if e := readBody(w, r, &a); e != nil {
			respond(w, nil, e)
			return
		}
		h.mu.Lock()
		defer h.mu.Unlock()
		id, e := h.join(a.Name, a.Credential)
		respond(w, id, e)
	})
	mux.HandleFunc("GET /peers", func(w http.ResponseWriter, r *http.Request) {
		h.mu.Lock()
		defer h.mu.Unlock()
		auth := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if h.E.Credentials[auth] == "" {
			http.Error(w, "Mitgliedschaft erforderlich", 403)
			return
		}
		ip, _, _ := net.SplitHostPort(r.RemoteAddr)
		n, e := strconv.Atoi(r.URL.Query().Get("port"))
		if e == nil && n > 1023 && n < 65536 {
			h.peers[auth] = peer{"http://" + net.JoinHostPort(ip, strconv.Itoa(n)), time.Now()}
		}
		var peers []string
		for k, p := range h.peers {
			if time.Since(p.Seen) > 60*time.Second {
				delete(h.peers, k)
			} else if k != auth {
				peers = append(peers, p.URL)
			}
		}
		respond(w, peers, nil)
	})
	mux.HandleFunc("/arcade", h.arcadeHTTP)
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

type Link struct{ Host, Name, Credential, ID, Event string }
type Status struct {
	Have, Total int64
	Ready       bool
	Error       string
}
type Client struct {
	internet        *preshare
	mu              sync.RWMutex
	link            Link
	cache, peerPort string
	status          map[string]Status
	verified        map[string]bool
	blockMu         sync.RWMutex
	catalogRevision string
	gameURLs        map[string]string
}

func layers(p Package) []Package {
	if p.Shared != nil {
		return []Package{*p.Shared, p}
	}
	return []Package{p}
}
func (c *Client) dir(v View, p Package) string {
	b, _ := json.Marshal(p)
	return filepath.Join(c.cache, "games", hash([]byte(v.ID+hash(b))))
}
func (c *Client) set(alias string, s Status) { c.mu.Lock(); defer c.mu.Unlock(); c.status[alias] = s }

// The extra byte lets us reject oversized responses even without Content-Length.
var downloadBuffers = sync.Pool{New: func() any { b := make([]byte, chunkSize+65); return &b }}

func (c *Client) fetch(id string, hosts []string) error {
	if !validID(id) {
		return errors.New("Ungültige Block-ID")
	}
	c.blockMu.RLock()
	verified := c.verified[id]
	c.blockMu.RUnlock()
	if verified {
		return nil
	}
	path := filepath.Join(c.cache, "blocks", id)
	if b, e := os.ReadFile(path); e == nil && hash(b) == id {
		c.blockMu.Lock()
		c.verified[id] = true
		c.blockMu.Unlock()
		return nil
	}
	buf := downloadBuffers.Get().(*[]byte)
	defer downloadBuffers.Put(buf)
	if c.internet != nil {
		if data := c.internet.cached(id, *buf); data != nil {
			if e := atomicFile(path, func(f *os.File) error { _, e := f.Write(data); return e }); e != nil {
				return e
			}
			c.blockMu.Lock()
			c.verified[id] = true
			c.blockMu.Unlock()
			return nil
		}
	}
	for _, host := range hosts {
		r, e := httpc.Get(host + "/blocks/" + id)
		if e != nil {
			continue
		}
		if r.StatusCode != http.StatusOK {
			r.Body.Close()
			continue
		}
		n, e := io.ReadFull(r.Body, *buf)
		b := (*buf)[:n]
		r.Body.Close()
		if e != io.ErrUnexpectedEOF || hash(b) != id {
			continue
		}
		if e = atomicFile(path, func(f *os.File) error { _, e := f.Write(b); return e }); e != nil {
			return e
		}
		c.blockMu.Lock()
		c.verified[id] = true
		c.blockMu.Unlock()
		return nil
	}
	return errors.New("Block fehlt · erneuter Versuch folgt")
}
func (c *Client) syncLoop() {
	for {
		c.syncOnce()
		time.Sleep(2 * time.Second)
	}
}
func (c *Client) connection() Link { c.mu.RLock(); defer c.mu.RUnlock(); return c.link }
func (c *Client) syncOnce() {
	l := c.connection()
	if l.ID == "" {
		return
	}
	var peers []string
	_ = call("GET", l.Host+"/peers?port="+c.peerPort, l.Credential, nil, &peers)
	var v View
	if call("GET", l.Host+"/event?platform="+runtime.GOOS+"&known="+c.catalogRevision, l.Credential, nil, &v) != nil || v.ID != l.Event || len(v.Games) == 0 {
		return
	}
	complete := true
	seen := 0
	for i, g := range v.Games {
		if g.Alias == v.Selected {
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
		for _, part := range layers(p) {
			ids = append(ids, part.Chunks...)
			s.Total += part.Bytes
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
				choices := slices.Clone(peers)
				for id := range jobs {
					rand.Shuffle(len(choices), func(i, j int) { choices[i], choices[j] = choices[j], choices[i] })
					hosts := append(slices.Clone(choices[:min(2, len(choices))]), l.Host)
					err := c.fetch(id, hosts)
					var size int64
					if err == nil {
						var st os.FileInfo
						st, err = os.Stat(filepath.Join(c.cache, "blocks", id))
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
		for result := range results {
			if result.err != nil {
				s.Error = result.err.Error()
			}
			s.Have += result.bytes
			c.set(g.Alias, s)
		}
		if c.connection() != l {
			return
		}
		if s.Have == s.Total && p.Entry != "" {
			target := c.dir(v, p)
			if _, e := os.Stat(filepath.Join(target, filepath.FromSlash(p.Entry))); os.IsNotExist(e) {
				e = os.MkdirAll(filepath.Dir(target), 0700)
				if e == nil {
					e = install(p, filepath.Join(c.cache, "blocks"), target)
				}
				if e != nil {
					s.Error = e.Error()
				}
			}
			s.Ready = s.Error == ""
		}
		if s.Error != "" || s.Have != s.Total {
			complete = false
			if p.Entry != "" {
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
