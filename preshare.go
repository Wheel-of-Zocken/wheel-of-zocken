package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/netip"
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

	"github.com/syncthing/syncthing/lib/protocol"
)

// Each share is a frozen platform-specific set of ciphertext blocks.
type internetShare struct {
	ID, Mode string
	Bytes    int64
	Devices  []string
}
type internetSettings struct {
	Limits      limits
	Nodes       []nodeShare
	LegacyNodes []nodeShare `json:"NAS,omitempty"`
	Enabled     bool
	LocalRelay  string            `json:",omitempty"`
	RelayHints  map[string]string `json:",omitempty"`
	Shares      []internetShare
}
type preshare struct {
	matching            bool
	overlay             netip.Prefix
	mu                  sync.Mutex
	root, id, downloads string
	settings            internetSettings
	engine              syncEngine
	lan                 map[string]internetShare
	addresses           map[string]string
}

func validDevice(id string) bool {
	device, e := protocol.DeviceIDFromString(id)
	return e == nil && device.String() == id && device != protocol.EmptyDeviceID && device != protocol.LocalDeviceID
}
func openPreshare(cache string) (*preshare, error) {
	root, e := filepath.Abs(filepath.Join(cache, "preshare"))
	if e != nil {
		return nil, e
	}
	p := &preshare{root: root}
	b, e := os.ReadFile(filepath.Join(root, "settings.json"))
	if errors.Is(e, os.ErrNotExist) {
		return p, nil
	}
	if e != nil {
		return nil, e
	}
	if err := json.Unmarshal(b, &p.settings); err != nil {
		return nil, err
	}
	if len(p.settings.Nodes) == 0 {
		p.settings.Nodes = p.settings.LegacyNodes
	}
	p.settings.LegacyNodes = nil
	return p, nil
}
func (p *preshare) folder(s internetShare) string { return filepath.Join(p.shareRoot(), s.Mode, s.ID) }
func (p *preshare) save() error {
	if e := saveJSON(filepath.Join(p.root, "settings.json"), p.settings); e != nil {
		return e
	}
	return p.apply()
}
func (p *preshare) pair(s internetShare, device string) error {
	if device == p.id {
		return errors.New("Gerätecode gehört zu diesem Rechner")
	}
	s.Devices = []string{device}
	idx := slices.IndexFunc(p.settings.Shares, func(old internetShare) bool { return old.ID == s.ID })
	if idx >= 0 {
		old := p.settings.Shares[idx]
		if old.Mode != s.Mode || old.Bytes != s.Bytes {
			return errors.New("Freigabe kollidiert mit vorhandenem Archiv")
		}
		s.Devices = slices.Clone(old.Devices)
		if !slices.Contains(s.Devices, device) {
			s.Devices = append(s.Devices, device)
		}
		p.settings.Shares[idx] = s
	} else {
		p.settings.Shares = append(p.settings.Shares, s)
	}
	p.settings.Enabled = true
	return p.save()
}
func (p *preshare) offer(h *Host, code string) (string, error) {
	fields := strings.Split(code, "/")
	if len(fields) != 3 || fields[0] != "woz1" || !validDevice(fields[2]) || !slices.Contains([]string{"linux", "darwin", "windows"}, fields[1]) {
		return "", errors.New("Gerätecode ungültig")
	}
	s, err := p.snapshot(h, fields[1])
	if err != nil {
		return "", err
	}
	if e := p.pair(s, fields[2]); e != nil {
		return "", e
	}
	invite := fmt.Sprintf("woz1/%s/%s/%s/%d", fields[1], p.id, s.ID, s.Bytes)
	// Public discovery may take time to propagate a new device. Include the
	// currently connected relay as an additional immediate rendezvous address.
	ctx, cancel := context.WithTimeout(context.Background(), 18*time.Second)
	defer cancel()
	for ctx.Err() == nil {
		if address := p.engine.relayAddress(); address != "" {
			if p.settings.LocalRelay != address {
				p.settings.LocalRelay = address
				if err := saveJSON(filepath.Join(p.root, "settings.json"), p.settings); err != nil {
					return "", err
				}
			}
			return invite + "/" + base64.RawURLEncoding.EncodeToString([]byte(address)), nil
		}
		select {
		case <-ctx.Done():
		case <-time.After(500 * time.Millisecond):
		}
	}
	return invite, nil
}
func (p *preshare) accept(code string) error {
	f := strings.Split(code, "/")
	if (len(f) != 5 && len(f) != 6) || f[0] != "woz1" || f[1] != runtime.GOOS || !validDevice(f[2]) || !validID(f[3]) {
		return errors.New("Einladung ungültig oder für eine andere Plattform")
	}
	n, e := strconv.ParseInt(f[4], 10, 64)
	if e != nil || n <= 0 {
		return errors.New("Ungültige Archivgröße")
	}
	if len(f) == 6 {
		decoded, e := base64.RawURLEncoding.DecodeString(f[5])
		if e != nil || !validRelay(string(decoded)) {
			return errors.New("Ungültige Relay-Adresse")
		}
		if p.settings.RelayHints == nil {
			p.settings.RelayHints = map[string]string{}
		}
		p.settings.RelayHints[f[2]] = string(decoded)
	}
	return p.pair(internetShare{ID: f[3], Mode: "receiveonly", Bytes: n}, f[2])
}
func (p *preshare) handle(a *App, w http.ResponseWriter, r *http.Request) {
	var in struct{ Op, Code string }
	if e := readBody(w, r, &in); e != nil {
		respond(w, nil, e)
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	var err error
	var result any = true
	switch in.Op {
	case "status":
		rows := []shareProgress{}
		for _, s := range p.settings.Shares {
			rows = append(rows, p.progress(s))
		}
		result = map[string]any{"Enabled": p.settings.Enabled, "Shares": rows, "InternetNodes": slices.ContainsFunc(p.settings.Nodes, func(n nodeShare) bool { return n.Internet })}
	case "pause", "resume":
		p.settings.Enabled = in.Op == "resume"
		err = p.save()
	case "device", "offer", "accept":
		if err = p.identity(); err != nil {
			break
		}
		switch in.Op {
		case "device":
			result = "woz1/" + runtime.GOOS + "/" + p.id
		case "accept":
			err = p.accept(strings.TrimSpace(in.Code))
		case "offer":
			a.mu.Lock()
			h := a.host
			a.mu.Unlock()
			if h == nil {
				err = errors.New("Controller erforderlich")
			} else {
				result, err = p.offer(h, strings.TrimSpace(in.Code))
			}
		}
	default:
		err = errors.New("Unbekannte Aktion")
	}
	respond(w, result, err)
}

func (p *preshare) importBlock(id, dst string, buf []byte) (bool, error) {
	p.mu.Lock()
	var dirs []string
	for _, s := range p.settings.Shares {
		dirs = append(dirs, p.folder(s))
	}
	for _, s := range p.lan {
		dirs = append(dirs, p.folder(s))
	}
	p.mu.Unlock()
	for _, dir := range dirs {
		path := filepath.Join(dir, id)
		if ok, err := copyVerifiedBlock(path, dst, id, buf); ok || err != nil {
			return ok, err
		}
	}
	return false, nil
}

func copyVerifiedBlock(path, dst, id string, buf []byte) (bool, error) {
	st, e := os.Lstat(path)
	if e != nil || !st.Mode().IsRegular() || st.Size() >= int64(len(buf)) {
		return false, nil
	}
	f, e := os.Open(path)
	if e != nil {
		return false, nil
	}
	opened, statErr := f.Stat()
	n, e := io.ReadFull(f, buf)
	f.Close()
	if statErr != nil || e != io.ErrUnexpectedEOF || hash(buf[:n]) != id {
		return false, nil
	}
	// Syncthing replaces completed files atomically. Keep a second name for the
	// same verified file so a LAN join does not double the game's disk usage.
	if os.Link(path, dst) == nil {
		linked, err := os.Lstat(dst)
		if err == nil && os.SameFile(opened, linked) {
			return true, nil
		}
		_ = os.Remove(dst)
	}
	err := atomicFile(dst, func(f *os.File) error { _, err := f.Write(buf[:n]); return err })
	return err == nil, err
}

type shareProgress struct {
	Mode, State string
	Have, Total int64
}

func (p *preshare) progress(s internetShare) shareProgress {
	row := shareProgress{Mode: s.Mode, Total: s.Bytes, State: "Pausiert"}
	if !p.settings.Enabled {
		return row
	}
	if p.engine.lastErr != nil {
		row.State = p.engine.lastErr.Error()
		return row
	}
	row.State = "Verbindung wird aufgebaut"
	if p.engine.app == nil {
		return row
	}
	if err := p.engine.app.Error(); err != nil {
		row.State = err.Error()
		return row
	}
	model := p.engine.app.Internals
	counts, e := model.LocalSize(s.ID)
	if e != nil {
		return row
	}
	row.Have = counts.Bytes
	state, _, e := model.FolderState(s.ID)
	switch {
	case e != nil:
		row.State = e.Error()
	case row.Have >= row.Total:
		row.State = "Lokal vollständig"
	case state == "syncing":
		row.State = "Lädt"
	case state == "scanning":
		row.State = "Prüft lokale Dateien"
	default:
		row.State = "Warte auf Gegenstelle"
	}
	return row
}

func validRelay(address string) bool {
	u, e := url.Parse(address)
	if e != nil || u.Scheme != "relay" || u.User != nil || u.Fragment != "" || u.Path != "/" || !validDevice(u.Query().Get("id")) {
		return false
	}
	ip, e := netip.ParseAddrPort(u.Host)
	return e == nil && ip.Port() != 0 && ip.Addr().IsGlobalUnicast() && !ip.Addr().IsPrivate() && ip.Addr().Zone() == "" && len(u.Query()) == 1
}
func snapshotPlan(h *Host, platform string) (internetShare, []string, error) {
	h.mu.Lock()
	event := h.E.ID
	ids := map[string]bool{}
	for _, g := range h.E.Games {
		pkg, ok := g.Packages[platform]
		if !ok {
			pkg = g.Packages["web"]
		}
		// Include encrypted server assets in the same LAN/distribution snapshot.
		// Only revealed members receive the server manifest and key.
		parts := layers(pkg)
		if g.Mods != nil && pkg.Entry != "" {
			parts = append(parts, *g.Mods)
		}
		for _, part := range parts {
			for _, id := range part.Chunks {
				ids[id] = true
			}
		}
	}
	h.mu.Unlock()
	var list []string
	for id := range ids {
		if !validID(id) {
			return internetShare{}, nil, errors.New("Ungültiger Archivblock")
		}
		list = append(list, id)
	}
	slices.Sort(list)
	if len(list) == 0 {
		return internetShare{}, nil, errors.New("Keine Pakete für diese Plattform vorbereitet")
	}
	s := internetShare{ID: hash([]byte(event + "/" + platform + "/" + strings.Join(list, "/"))), Mode: "sendonly"}
	return s, list, nil
}

func (p *preshare) snapshot(h *Host, platform string) (internetShare, error) {
	s, list, err := snapshotPlan(h, platform)
	if err != nil {
		return internetShare{}, err
	}
	dir := p.folder(s)
	if e := os.MkdirAll(dir, 0700); e != nil {
		return internetShare{}, e
	}
	var total atomic.Int64
	err = forBlocks(list, func(id string) error {
		size, err := snapshotBlock(h.storage, dir, id)
		total.Add(size)
		return err
	})
	if err != nil {
		return internetShare{}, err
	}
	s.Bytes = total.Load()
	return s, nil
}

// Bound concurrent I/O and memory even for very large archives. Each ID must
// be unique so two workers never publish to the same destination.
func forBlocks(ids []string, fn func(string) error) error {
	var wg sync.WaitGroup
	var next atomic.Int64
	var failed atomic.Pointer[error]
	for range min(len(ids), runtime.GOMAXPROCS(0), 4) {
		wg.Go(func() {
			for failed.Load() == nil {
				i := next.Add(1) - 1
				if i >= int64(len(ids)) {
					return
				}
				if err := fn(ids[i]); err != nil {
					failed.CompareAndSwap(nil, &err)
					return
				}
			}
		})
	}
	wg.Wait()
	if err := failed.Load(); err != nil {
		return *err
	}
	return nil
}

func snapshotBlock(storage, dir, id string) (int64, error) {
	src, dst := filepath.Join(storage, id), filepath.Join(dir, id)
	st, e := os.Lstat(dst)
	if e == nil && st.Mode().IsRegular() {
		return st.Size(), nil
	}
	if !errors.Is(e, os.ErrNotExist) {
		return 0, errors.New("Ungültiger lokaler Archivblock")
	}
	st, e = os.Lstat(src)
	if e != nil {
		return 0, e
	}
	if !st.Mode().IsRegular() {
		return 0, errors.New("Archivblock ist keine Datei")
	}
	if e = os.Link(src, dst); e != nil {
		e = atomicFile(dst, func(f *os.File) error {
			in, e := os.Open(src)
			if e != nil {
				return e
			}
			defer in.Close()
			_, e = io.Copy(f, in)
			return e
		})
	}
	if e != nil {
		return 0, e
	}
	return st.Size(), nil
}
