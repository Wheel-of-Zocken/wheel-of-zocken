package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Each share is a frozen platform-specific set of ciphertext blocks.
type internetShare struct {
	ID, Mode string
	Bytes    int64
	Devices  []string
}
type internetSettings struct {
	Enabled    bool
	LocalRelay string            `json:",omitempty"`
	RelayHints map[string]string `json:",omitempty"`
	Shares     []internetShare
}
type preshare struct {
	mu                   sync.Mutex
	root                 string
	settings             internetSettings
	id, binary, api, key string
	cancel               context.CancelFunc
	done                 chan struct{}
}

var deviceID = regexp.MustCompile("^[A-Z2-7]{7}(-[A-Z2-7]{7}){7}$")

// Syncthing IDs contain four groups of 13 base32 digits plus a Luhn32 digit.
func validDevice(id string) bool {
	if !deviceID.MatchString(id) {
		return false
	}
	const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567"
	raw := strings.ReplaceAll(id, "-", "")
	for i := 0; i < len(raw); i += 14 {
		sum := 0
		for j := 0; j < 13; j++ {
			digit := strings.IndexByte(alphabet, raw[i+j]) * (1 + j%2)
			sum += digit/32 + digit%32
		}
		if raw[i+13] != alphabet[(32-sum%32)%32] {
			return false
		}
	}
	return true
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
	return p, json.Unmarshal(b, &p.settings)
}
func (p *preshare) identity() error {
	if p.id != "" {
		return nil
	}
	exe, e := os.Executable()
	if e != nil {
		return e
	}
	name := "syncthing"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	bin := filepath.Join(filepath.Dir(exe), name)
	if _, e = os.Stat(bin); e != nil {
		bin, e = exec.LookPath(name)
		if e != nil {
			return errors.New("Portable Ausgabe mit Syncthing verwenden oder syncthing im PATH bereitstellen")
		}
	}
	home := filepath.Join(p.root, "engine")
	if _, e = os.Stat(filepath.Join(home, "cert.pem")); errors.Is(e, os.ErrNotExist) {
		if out, e := exec.Command(bin, "generate", "--home="+home).CombinedOutput(); e != nil {
			return fmt.Errorf("Syncthing: %s (%w)", out, e)
		}
	}
	out, e := exec.Command(bin, "device-id", "--home="+home).Output()
	if e != nil {
		return e
	}
	id := strings.TrimSpace(string(out))
	if !deviceID.MatchString(id) {
		return errors.New("Ungültige Syncthing-Identität")
	}
	p.id, p.binary = id, bin
	return nil
}

type syncDevice struct {
	ID        string   `xml:"id,attr"`
	Addresses []string `xml:"address,omitempty"`
}
type syncFolder struct {
	ID      string       `xml:"id,attr"`
	Mode    string       `xml:"type,attr"`
	Path    string       `xml:"path,attr"`
	Devices []syncDevice `xml:"device"`
}
type syncConfig struct {
	XMLName   xml.Name     `xml:"configuration"`
	Version   int          `xml:"version,attr"`
	Devices   []syncDevice `xml:"device"`
	Folders   []syncFolder `xml:"folder"`
	Address   string       `xml:"gui>address"`
	Key       string       `xml:"gui>apikey"`
	User      string       `xml:"gui>user"`
	Password  string       `xml:"gui>password"`
	Listeners []string     `xml:"options>listenAddress"`
}

func (p *preshare) folder(s internetShare) string { return filepath.Join(p.root, s.Mode, s.ID) }
func (p *preshare) stopLocked() {
	if p.cancel != nil {
		p.cancel()
		<-p.done
		p.cancel = nil
	}
}
func (p *preshare) apply() error {
	p.stopLocked()
	if !p.settings.Enabled {
		return nil
	}
	if e := p.identity(); e != nil {
		return e
	}
	ln, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		return e
	}
	address := ln.Addr().String()
	ln.Close()
	cfg := syncConfig{Version: 52, User: "private", Password: token(), Address: address, Key: token(), Listeners: []string{"tcp://:0", "quic://:0", "dynamic+https://relays.syncthing.net/endpoint"}}
	if validRelay(p.settings.LocalRelay) {
		cfg.Listeners = append(cfg.Listeners, p.settings.LocalRelay)
	}
	seen := map[string]bool{}
	for _, s := range p.settings.Shares {
		f := syncFolder{ID: s.ID, Mode: s.Mode, Path: p.folder(s)}
		if e = os.MkdirAll(f.Path, 0700); e != nil {
			return e
		}
		for _, id := range append(slices.Clone(s.Devices), p.id) {
			f.Devices = append(f.Devices, syncDevice{ID: id})
			if !seen[id] {
				d := syncDevice{ID: id, Addresses: []string{"dynamic"}}
				if relay := p.settings.RelayHints[id]; relay != "" {
					d.Addresses = append(d.Addresses, relay)
				}
				cfg.Devices = append(cfg.Devices, d)
				seen[id] = true
			}
		}
		cfg.Folders = append(cfg.Folders, f)
	}
	home := filepath.Join(p.root, "engine")
	if e = atomicFile(filepath.Join(home, "config.xml"), func(f *os.File) error { return xml.NewEncoder(f).Encode(cfg) }); e != nil {
		return e
	}
	p.api, p.key = "http://"+address, cfg.Key
	ctx, cancel := context.WithCancel(context.Background())
	command := func() *exec.Cmd {
		cmd := exec.CommandContext(ctx, p.binary, "serve", "--home="+home, "--no-browser", "--no-restart", "--no-upgrade")
		cmd.Env = append(os.Environ(), "STMONITORED=yes")
		cmd.Stderr = os.Stderr
		return cmd
	}
	cmd := command()
	if e = cmd.Start(); e != nil {
		cancel()
		return e
	}
	p.cancel, p.done = cancel, make(chan struct{})
	go func(done chan struct{}) {
		defer close(done)
		for {
			_ = cmd.Wait()
			select {
			case <-ctx.Done():
				return
			case <-time.After(4 * time.Second):
			}
			cmd = command()
			if err := cmd.Start(); err != nil {
				log.Print(err)
			}
		}
	}(p.done)
	return nil
}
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
	if e := saveJSON(filepath.Join(p.root, "settings.json"), p.settings); e != nil {
		return e
	}
	if p.cancel != nil && p.updateShare(s, device) == nil {
		return nil
	}
	return p.apply()
}
func (p *preshare) offer(h *Host, code string) (string, error) {
	fields := strings.Split(code, "/")
	if len(fields) != 3 || fields[0] != "woz1" || !validDevice(fields[2]) || !slices.Contains([]string{"linux", "darwin", "windows"}, fields[1]) {
		return "", errors.New("Gerätecode ungültig")
	}
	h.mu.Lock()
	event := h.E.ID
	ids := map[string]bool{}
	for _, g := range h.E.Games {
		pkg, ok := g.Packages[fields[1]]
		if !ok {
			pkg = g.Packages["web"]
		}
		for _, part := range layers(pkg) {
			for _, id := range part.Chunks {
				ids[id] = true
			}
		}
	}
	h.mu.Unlock()
	var list []string
	for id := range ids {
		if !validID(id) {
			return "", errors.New("Ungültiger Archivblock")
		}
		list = append(list, id)
	}
	slices.Sort(list)
	if len(list) == 0 {
		return "", errors.New("Keine Pakete für diese Plattform vorbereitet")
	}
	s := internetShare{ID: hash([]byte(event + "/" + fields[1] + "/" + strings.Join(list, "/"))), Mode: "sendonly"}
	dir := p.folder(s)
	if e := os.MkdirAll(dir, 0700); e != nil {
		return "", e
	}
	for _, id := range list {
		src, dst := filepath.Join(h.storage, id), filepath.Join(dir, id)
		st, e := os.Lstat(src)
		if e != nil {
			return "", e
		}
		if !st.Mode().IsRegular() {
			return "", errors.New("Archivblock ist keine Datei")
		}
		if _, e = os.Stat(dst); errors.Is(e, os.ErrNotExist) {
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
		}
		if e != nil {
			return "", e
		}
		s.Bytes += st.Size()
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
		var status struct {
			ConnectionServiceStatus map[string]struct{ WANAddresses []string }
		}
		if p.query(ctx, "system/status", &status) == nil {
			for _, listener := range []string{p.settings.LocalRelay, "dynamic+https://relays.syncthing.net/endpoint"} {
				for _, address := range status.ConnectionServiceStatus[listener].WANAddresses {
					if !validRelay(address) {
						continue
					}
					if address != p.settings.LocalRelay {
						p.settings.LocalRelay = address
						if err := saveJSON(filepath.Join(p.root, "settings.json"), p.settings); err != nil {
							return "", err
						}
					}
					return invite + "/" + base64.RawURLEncoding.EncodeToString([]byte(address)), nil
				}
			}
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
			rows = append(rows, p.progress(r.Context(), s))
		}
		result = map[string]any{"Enabled": p.settings.Enabled, "Shares": rows}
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
		if s.Mode == "receiveonly" {
			dirs = append(dirs, p.folder(s))
		}
	}
	p.mu.Unlock()
	for _, dir := range dirs {
		path := filepath.Join(dir, id)
		st, e := os.Lstat(path)
		if e != nil || !st.Mode().IsRegular() || st.Size() >= int64(len(buf)) {
			continue
		}
		f, e := os.Open(path)
		if e != nil {
			continue
		}
		opened, statErr := f.Stat()
		n, e := io.ReadFull(f, buf)
		f.Close()
		if statErr != nil || e != io.ErrUnexpectedEOF || hash(buf[:n]) != id {
			continue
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
	return false, nil
}

type shareProgress struct {
	Mode, State string
	Have, Total int64
}

func (p *preshare) progress(ctx context.Context, s internetShare) shareProgress {
	row := shareProgress{Mode: s.Mode, Total: s.Bytes, State: "Pausiert"}
	if !p.settings.Enabled {
		return row
	}
	row.State = "Verbindung wird aufgebaut"
	if p.api == "" {
		return row
	}
	var status struct {
		LocalBytes   int64
		State, Error string
		PullErrors   int
	}
	if p.query(ctx, "db/status?folder="+s.ID, &status) != nil {
		return row
	}
	row.Have = status.LocalBytes
	switch {
	case status.Error != "":
		row.State = status.Error
	case status.PullErrors > 0:
		row.State = "Synchronisationsfehler"
	case row.Have >= row.Total:
		row.State = "Lokal vollständig"
	case status.State == "syncing":
		row.State = "Lädt"
	case status.State == "scanning":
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
func (p *preshare) query(ctx context.Context, endpoint string, out any) error {
	req, e := http.NewRequestWithContext(ctx, "GET", p.api+"/rest/"+endpoint, nil)
	if e != nil {
		return e
	}
	req.Header.Set("X-API-Key", p.key)
	res, e := (&http.Client{Timeout: time.Second}).Do(req)
	if e != nil {
		return e
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("Syncthing: %s", res.Status)
	}
	return json.NewDecoder(res.Body).Decode(out)
}

// Update a running engine in place so adding a player does not disconnect everyone else.
func (p *preshare) updateShare(s internetShare, device string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	var cfg map[string]json.RawMessage
	if err := p.query(ctx, "config", &cfg); err != nil {
		return err
	}
	var devices, folders []map[string]any
	if err := json.Unmarshal(cfg["devices"], &devices); err != nil {
		return err
	}
	if err := json.Unmarshal(cfg["folders"], &folders); err != nil {
		return err
	}
	var defaults struct{ Device, Folder map[string]any }
	if err := json.Unmarshal(cfg["defaults"], &defaults); err != nil {
		return err
	}
	d := defaults.Device
	if d == nil || defaults.Folder == nil {
		return errors.New("Syncthing-Konfigurationsvorlage fehlt")
	}
	i := slices.IndexFunc(devices, func(v map[string]any) bool { return v["deviceID"] == device })
	if i >= 0 {
		d = devices[i]
	} else {
		devices = append(devices, d)
	}
	d["deviceID"] = device
	addresses := []string{"dynamic"}
	if relay := p.settings.RelayHints[device]; relay != "" {
		addresses = append(addresses, relay)
	}
	d["addresses"] = addresses
	f := defaults.Folder
	i = slices.IndexFunc(folders, func(v map[string]any) bool { return v["id"] == s.ID })
	if i >= 0 {
		f = folders[i]
	} else {
		folders = append(folders, f)
	}
	f["id"], f["type"], f["path"] = s.ID, s.Mode, p.folder(s)
	var peers []map[string]string
	for _, id := range append(slices.Clone(s.Devices), p.id) {
		peers = append(peers, map[string]string{"deviceID": id})
	}
	f["devices"] = peers
	if err := os.MkdirAll(p.folder(s), 0700); err != nil {
		return err
	}
	cfg["devices"], _ = json.Marshal(devices)
	cfg["folders"], _ = json.Marshal(folders)
	body, err := json.Marshal(cfg)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, "PUT", p.api+"/rest/config", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("X-API-Key", p.key)
	req.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("Syncthing: %s", res.Status)
	}
	return nil
}
