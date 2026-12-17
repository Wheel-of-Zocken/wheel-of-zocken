package main

import (
	"bufio"
	"bytes"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Snapshots pin their matching helper. An unpacked source build can use a
// locally compiled sibling binary. Never search PATH for the elevated program.
var helperHash string

type overlay struct {
	links          map[string]*directLink
	waiting        time.Time
	serviceChecked time.Time
	serviceIssue   string
	missingSince   time.Time
	diagnostics    *lanChecks
	offers         sync.Map
	mu             sync.Mutex
	conn           net.Conn
	decoder        *json.Decoder
	state          overlayState
	current        *overlayConfig
	next           int
}
type overlayConfig struct {
	Internet  bool     `json:"-"`
	Op        string   `json:"op"`
	Network   string   `json:"network"`
	Address   string   `json:"address"`
	Key       string   `json:"key"`
	Host      bool     `json:"host"`
	Endpoints []string `json:"endpoints"`
	Port      int      `json:"port"`
	MTU       int      `json:"mtu"`
	Broadcast bool     `json:"broadcast"`
	Latency   bool     `json:"latency"`
}
type overlayInvite struct {
	DirectUntil           int64 `json:",omitempty"`
	Network, Key, Address string
	Endpoints             []string
	Expires               int64
}
type guest struct {
	ID, Name, Address string
	Expires           int64
}
type overlayResult struct {
	UDPListening           *bool
	Device, Routing, Error string
	Running                bool
	Peers                  []struct {
		IP       string
		Direct   bool
		MS, Loss *float64
		RX, TX   *int64
		Protocol string
	}
}

// Keep both sets of invitation endpoints in memory so the player can change
// transport when recreating the adapter, without requesting another code.
func (cfg overlayConfig) forTransport(transport string) (overlayConfig, error) {
	if cfg.Host || transport == "" {
		return cfg, nil
	}
	if transport != "udp" && transport != "tcp" {
		return cfg, errors.New("Unbekanntes Transportprotokoll")
	}
	cfg.Endpoints = slices.DeleteFunc(slices.Clone(cfg.Endpoints), func(endpoint string) bool {
		return !strings.HasPrefix(endpoint, transport+"://")
	})
	if len(cfg.Endpoints) == 0 {
		return cfg, errors.New("Keine passende LAN-Adresse")
	}
	return cfg, nil
}

type overlayState struct {
	Routes       map[string]*linkRoute
	Failed       map[string]bool
	ServiceIssue string
	Checks       *lanChecks
	LocalOnly    bool
	Transport    string
	Service      bool
	Eligible     []Player
	Internet     bool
	overlayResult
	Active, Hosting, Broadcast, Latency bool
	Address, Controller, Invite         string
	Guests                              []guest
	Port, MTU                           int
	Expires                             int64
}
type overlayInput struct {
	volunteer                    *directLink
	app                          *App
	LocalOnly                    bool
	Transport                    string
	Internet                     bool
	Op, Code, Name, ID, Endpoint string
	Port, MTU, Hours             int
	Broadcast, Latency           bool
}

func helperPath() (string, error) {
	exe, e := os.Executable()
	if e != nil {
		return "", e
	}
	path := filepath.Join(filepath.Dir(exe), "zockrad-lan")
	if runtime.GOOS == "windows" {
		path += ".exe"
	}
	data, e := os.ReadFile(path)
	if e != nil {
		return "", errors.New("Netzwerkhelfer fehlt. Bitte das vollständige App-Paket entpacken.")
	}
	if helperHash != "" && hash(data) != helperHash {
		return "", errors.New("Netzwerkhelfer passt nicht zur App. Bitte Paket neu entpacken.")
	}
	return path, nil
}
func helperCommand(path, port, nonce string) *exec.Cmd {
	switch runtime.GOOS {
	case "windows":
		// Pass the path via an environment variable, never as PowerShell source.
		cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-Command", "Start-Process -FilePath $env:WOZ_HELPER -ArgumentList '"+port+"','"+nonce+"' -Verb RunAs -Wait -WindowStyle Hidden -ErrorAction Stop")
		cmd.Env = append(os.Environ(), "WOZ_HELPER="+path)
		return cmd
	case "darwin":
		return exec.Command("/usr/bin/osascript", "-e", `on run argv
 do shell script (quoted form of item 1 of argv & " " & item 2 of argv & " " & item 3 of argv) with administrator privileges
 end run`, path, port, nonce)
	default:
		if os.Geteuid() == 0 {
			return exec.Command(path, port, nonce)
		}
		return exec.Command("pkexec", path, port, nonce)
	}
}
func (o *overlay) open() error {
	if o.conn != nil {
		return nil
	}
	path, e := helperPath()
	if e != nil {
		return e
	}
	if runtime.GOOS == "windows" && driverHash != "" {
		if _, e = verifyDrivers(filepath.Dir(path), driverHash); e != nil {
			return e
		}
	}
	ln, e := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if e != nil {
		return e
	}
	defer ln.Close()
	nonce := hex.EncodeToString(randomBytes(32))
	port := ln.Addr().(*net.TCPAddr).Port
	wait := 90 * time.Second
	if _, e := os.Stat(serviceKey()); e == nil {
		wait = 5 * time.Second
		if err := useLANService(serviceRequest{Port: port, Nonce: nonce, Digest: helperHash}, nil, nil); err != nil {
			return fmt.Errorf("LAN-Dienst prüfen oder entfernen: %w", err)
		}
	} else {
		cmd := helperCommand(path, strconv.Itoa(port), nonce)
		cmd.Dir = filepath.Dir(path)
		if e = cmd.Start(); e != nil {
			return fmt.Errorf("Netzwerkhelfer konnte nicht starten: %w", e)
		}
		go func() { _ = cmd.Wait(); ln.Close() }()
	}
	_ = ln.SetDeadline(time.Now().Add(wait))
	for {
		c, e := ln.Accept()
		if e != nil {
			return errors.New("Netzwerkhelfer nicht gestartet. Administrationsfreigabe und Systemvoraussetzungen prüfen.")
		}
		_ = c.SetDeadline(time.Now().Add(2 * time.Second))
		reader := bufio.NewReader(c)
		line, e := reader.ReadSlice('\n')
		if e == nil && subtle.ConstantTimeCompare(bytes.TrimSuffix(line, []byte{'\n'}), []byte(nonce)) == 1 {
			o.conn = c
			o.decoder = json.NewDecoder(reader)
			return nil
		}
		c.Close()
	}
}
func (o *overlay) clearLinks() {
	for _, l := range o.links {
		l.close()
	}
	o.links = nil
	o.waiting = time.Time{}
}
func (o *overlay) track(id string, l *directLink) {
	if o.links == nil {
		o.links = map[string]*directLink{}
	}
	o.links[id] = l
}
func (o *overlay) close() {
	o.clearLinks()
	if o.conn != nil {
		_ = o.conn.Close()
	}
	o.offers.Clear()
	o.conn = nil
	o.decoder = nil
	o.current = nil
	o.state = overlayState{}
	o.missingSince = time.Time{}
	o.serviceChecked = time.Time{}
	o.diagnostics = nil
}
func (o *overlay) rpc(in any) (out struct {
	overlayResult
	Key string
}, err error) {
	if o.conn == nil {
		return out, errors.New("Netzwerkhelfer nicht verbunden")
	}
	timeout := 10 * time.Second
	if msg, ok := in.(map[string]string); ok && msg["op"] == "status" {
		timeout = 3 * time.Second
	}
	_ = o.conn.SetDeadline(time.Now().Add(timeout))
	err = json.NewEncoder(o.conn).Encode(in)
	if err == nil {
		err = o.decoder.Decode(&out)
	}
	if err != nil {
		o.close()
		o.state.Error = "Verbindung zum Netzwerkhelfer verloren. Bitte erneut verbinden."
		if os.IsTimeout(err) {
			o.state.Error = "Netzwerkhelfer antwortet nicht. Bitte erneut verbinden."
		}
		return out, errors.New(o.state.Error)
	}
	if out.Error != "" {
		err = errors.New(out.Error)
	}
	return
}

func overlayPrefix(s string) netip.Prefix {
	a, err := netip.ParseAddr(s)
	if err != nil || !a.Is4() || a.As4()[0] != 10 {
		return netip.Prefix{}
	}
	return netip.PrefixFrom(a, 24).Masked()
}
func occupied(prefix netip.Prefix) bool {
	addrs, _ := net.InterfaceAddrs()
	for _, addr := range addrs {
		if p, e := netip.ParsePrefix(addr.String()); e == nil && p.Overlaps(prefix) {
			return true
		}
	}
	return false
}
func listenerAddresses(port int) []string {
	var out []string
	addrs, _ := net.InterfaceAddrs()
	for _, addr := range addrs {
		p, e := netip.ParsePrefix(addr.String())
		if e != nil || !p.Addr().Is4() || !p.Addr().IsGlobalUnicast() {
			continue
		}
		out = append(out, net.JoinHostPort(p.Addr().String(), strconv.Itoa(port)))
		if len(out) == 4 {
			break
		}
	}
	return out
}
func validEndpoint(s string) bool {
	h, p, e := net.SplitHostPort(s)
	if e != nil || len(h) == 0 || len(h) > 253 || h == "localhost" {
		return false
	}
	n, e := strconv.ParseUint(p, 10, 16)
	if e != nil || n < 1024 {
		return false
	}
	if ip, e := netip.ParseAddr(h); e == nil {
		return ip.IsGlobalUnicast() && ip.Zone() == ""
	}
	if !strings.Contains(h, ".") {
		return false
	}
	for _, c := range strings.ToLower(h) {
		if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '.' || c == '-') {
			return false
		}
	}
	return true
}
func (i overlayInvite) encode() string {
	data, _ := json.Marshal(i)
	prefix := "woz-lan1."
	if i.DirectUntil != 0 {
		prefix = "zockrad-lan3."
	}
	return prefix + base64.RawURLEncoding.EncodeToString(data)
}
func readOverlayInvite(code string) (i overlayInvite, err error) {
	bad := errors.New("Ungültige Einladung zum virtuellen LAN")
	raw, ok := strings.CutPrefix(strings.TrimSpace(code), "woz-lan1.")
	direct := !ok
	if direct {
		raw, ok = strings.CutPrefix(strings.TrimSpace(code), "zockrad-lan3.")
	}
	if !ok || len(raw) > 6000 {
		return i, bad
	}
	data, e := base64.RawURLEncoding.DecodeString(raw)
	if e != nil || json.Unmarshal(data, &i) != nil {
		return i, bad
	}
	key, e := base64.StdEncoding.DecodeString(i.Key)
	if e != nil || len(key) != 32 || len(i.Network) != 32 || !overlayPrefix(i.Address).IsValid() || len(i.Endpoints) == 0 || len(i.Endpoints) > 5 {
		return i, bad
	}
	if _, e = hex.DecodeString(i.Network); e != nil {
		return i, bad
	}
	ip := netip.MustParseAddr(i.Address).As4()
	if ip[3] < 2 || ip[3] > 254 {
		return i, bad
	}
	for _, s := range i.Endpoints {
		if !direct && !validEndpoint(s) {
			return i, bad
		}
	}
	if direct != (i.DirectUntil != 0) {
		return i, bad
	}
	if direct {
		_, _, _, e := invitationPaths(i.Endpoints[0])
		if e != nil || len(i.Endpoints) != 1 || i.DirectUntil > time.Now().Add(introWindow+time.Minute).Unix() {
			return i, bad
		}
		if i.DirectUntil <= time.Now().Unix() {
			return i, errExpired
		}
	}
	if i.Expires <= time.Now().Unix() {
		return i, errors.New("Einladung abgelaufen. Bitte neuen Code anfordern.")
	}
	return i, nil
}

func (p *preshare) excludeOverlay(prefix netip.Prefix) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.overlay == prefix {
		return nil
	}
	p.overlay = prefix
	if p.active() {
		return p.apply()
	}
	return nil
}
func (o *overlay) start(in overlayInput, p *preshare) error {
	if o.current != nil {
		return errors.New("Zuerst das aktuelle virtuelle LAN verlassen")
	}
	if in.MTU < 1280 || in.MTU > 1400 || in.Port < 1024 || in.Port > 65535 {
		return errors.New("MTU oder Port außerhalb des gültigen Bereichs")
	}
	cfg := overlayConfig{Internet: in.Internet, Op: "start", Host: in.Op == "create", MTU: in.MTU, Port: in.Port, Latency: in.Latency, Broadcast: in.Broadcast, Endpoints: []string{}}
	state := overlayState{Internet: in.Internet, Active: true, Hosting: cfg.Host, MTU: cfg.MTU, Port: cfg.Port, Broadcast: cfg.Broadcast, Latency: cfg.Latency}
	var direct, buddy netip.AddrPort
	var public, automatic bool
	if cfg.Host {
		for range 32 {
			b := randomBytes(2)
			cfg.Address = fmt.Sprintf("10.%d.%d.1", b[0], b[1])
			if !occupied(overlayPrefix(cfg.Address)) {
				break
			}
		}
		cfg.Network = hex.EncodeToString(randomBytes(16))
		cfg.Key = base64.StdEncoding.EncodeToString(randomBytes(32))
		o.next = 2
	} else {
		invite, e := readOverlayInvite(in.Code)
		if e != nil {
			return e
		}
		cfg.Address = invite.Address
		cfg.Key = invite.Key
		cfg.Network = invite.Network
		for _, s := range invite.Endpoints {
			cfg.Endpoints = append(cfg.Endpoints, "udp://"+s, "tcp://"+s)
		}
		state.LocalOnly = !slices.ContainsFunc(invite.Endpoints, internetEndpoint)
		state.Expires = invite.Expires
		state.Transport = in.Transport
		if invite.DirectUntil != 0 {
			direct, buddy, public, _ = invitationPaths(invite.Endpoints[0])
			automatic = true
			state.LocalOnly = false
			state.Transport = "udp"
		}
	}
	request, err := cfg.forTransport(state.Transport)
	if err != nil {
		return err
	}
	prefix := overlayPrefix(cfg.Address)
	if occupied(prefix) {
		return errors.New("Adressbereich bereits belegt. Regie muss ein neues virtuelles LAN erstellen.")
	}
	state.Address = cfg.Address
	state.Controller = prefix.Addr().Next().String()
	if e := o.open(); e != nil {
		return e
	}
	if automatic {
		link, e := openPaths(public)
		if e != nil {
			o.close()
			return e
		}
		cfg.Endpoints = []string{"udp://" + link.local.LocalAddr().String()}
		request = cfg
		link.buddy = buddy
		o.track("controller", link)
		o.waiting = time.Now()
		link.start(cfg.Key, direct, 0)
	}
	if e := p.excludeOverlay(prefix); e != nil {
		o.close()
		_ = p.excludeOverlay(netip.Prefix{})
		return e
	}
	if _, e := o.rpc(request); e != nil {
		o.close()
		_ = p.excludeOverlay(netip.Prefix{})
		return e
	}
	o.current = &cfg
	o.state = state
	return o.prepare(p)
}

// Ask the helper to configure discovery as soon as the adapter is ready.
// Slow driver initialization continues via watch even with the panel closed.
func (o *overlay) prepare(p *preshare) error {
	until := time.Now().Add(10 * time.Second)
	for {
		err := o.refresh()
		if err == nil && o.state.Running && o.state.Routing != "pending" && adapterPresent(o.current.Address) {
			return nil
		}
		if o.conn == nil || time.Now().After(until) {
			if err == nil {
				err = errors.New("Virtueller Adapter nicht bereit. Berechtigungen und Treiber prüfen.")
			}
			_ = o.stop(p)
			o.state.Error = err.Error()
			return err
		}
		time.Sleep(100 * time.Millisecond)
	}
}

func (o *overlay) invite(in overlayInput) (string, error) {
	if o.current == nil || !o.current.Host || o.next > 254 || in.Hours < 1 || in.Hours > 24 {
		return "", errors.New("Einladung nicht möglich")
	}
	name := strings.TrimSpace(in.Name)
	if name == "" || len([]rune(name)) > 40 {
		return "", errors.New("Name mit 1–40 Zeichen angeben")
	}
	var endpoints []string
	var link *directLink
	if s := strings.TrimSpace(in.Endpoint); s != "" && !in.LocalOnly {
		if !strings.Contains(s, ":") {
			s = net.JoinHostPort(s, strconv.Itoa(o.current.Port))
		}
		if !validEndpoint(s) {
			return "", errors.New("Adresse als Hostname oder IP mit Port angeben")
		}
		endpoints = []string{s}
	} else if o.current.Internet && !in.LocalOnly {
		var err error
		link, err = openPaths(in.app != nil && !in.app.relayOff.Load())
		if err != nil {
			return "", err
		}
		if in.app != nil {
			link.policy = &in.app.relayOff
		}
		link.parent = in.volunteer
		endpoints = []string{link.inviteAddress()}
	} else {
		for _, s := range listenerAddresses(o.current.Port) {
			h, _, _ := net.SplitHostPort(s)
			if h != o.state.Address && (!in.LocalOnly || !internetEndpoint(s)) {
				endpoints = append(endpoints, s)
			}
		}
	}
	if len(endpoints) == 0 {
		return "", errors.New("Keine erreichbare Adresse gefunden")
	}

	addr := overlayPrefix(o.current.Address).Addr().As4()
	addr[3] = byte(o.next)
	g := guest{hex.EncodeToString(randomBytes(8)), name, netip.AddrFrom4(addr).String(), time.Now().Add(time.Duration(in.Hours) * time.Hour).Unix()}
	result, e := o.rpc(map[string]any{"op": "invite", "guest": g.ID, "ttl": in.Hours * 3600})
	if e != nil {
		if link != nil {
			link.close()
		}
		return "", e
	}
	o.state.Guests = append(o.state.Guests, g)
	o.next++
	invite := overlayInvite{Network: o.current.Network, Key: result.Key, Address: g.Address, Endpoints: endpoints, Expires: g.Expires}
	if link != nil {
		invite.DirectUntil = time.Now().Add(introWindow).Unix()
		o.track(g.ID, link)
		link.start(result.Key, netip.AddrPort{}, o.current.Port)
	}
	return invite.encode(), nil
}
func (o *overlay) refresh() error {
	if o.current == nil {
		return nil
	}
	result, e := o.rpc(map[string]string{"op": "status"})
	if e != nil {
		return e
	}
	o.state.overlayResult = result.overlayResult
	return nil
}
func (o *overlay) stop(p *preshare) error {
	if o.current != nil {
		_, _ = o.rpc(map[string]string{"op": "stop"})
	}
	o.close()
	return p.excludeOverlay(netip.Prefix{})
}
func (o *overlay) watch(done <-chan struct{}, p *preshare) {
	tick := time.NewTicker(3 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-done:
			return
		case <-tick.C:
			o.mu.Lock()
			if o.current != nil {
				if o.state.Expires > 0 && o.state.Expires <= time.Now().Unix() {
					_ = o.stop(p)
				} else {
					o.checkSession(p)
				}
			}
			o.checkService()
			o.mu.Unlock()
		}
	}
}
func (a *App) overlayHandler(w http.ResponseWriter, r *http.Request) {
	host, _, _ := net.SplitHostPort(r.RemoteAddr)
	if !net.ParseIP(host).IsLoopback() {
		http.Error(w, "Nur lokal", 403)
		return
	}
	var in overlayInput
	if e := readBody(w, r, &in); e != nil {
		respond(w, nil, e)
		return
	}
	a.mu.Lock()
	h := a.host
	controller := h != nil
	in.app = a
	if controller && (in.Op == "invite" || in.Op == "offer") {
		in.volunteer = a.volunteer(in.ID)
	}
	a.mu.Unlock()
	o := &a.overlay
	o.mu.Lock()
	defer o.mu.Unlock()
	var err error
	var code string
	switch in.Op {
	case "serviceInstall", "serviceRemove", "serviceRestart":
		if o.conn != nil {
			err = errors.New("LAN zuerst schließen")
		} else {
			if in.Op == "serviceRestart" {
				var exe string
				if exe, err = os.Executable(); err == nil {
					err = elevateService(exe, "-lan-restart", "")
				}
			} else {
				err = configureLANService(in.Op == "serviceRemove")
			}
			if err == nil {
				o.serviceChecked = time.Time{}
				o.state.Error = ""
			}

		}
	case "status", "diagnose":
		if o.current != nil {
			o.checkSession(a.internet)
		}
		if in.Op == "diagnose" {
			o.serviceChecked = time.Time{}
			o.diagnostics = nil
		}
	case "accept":
		if controller || a.client == nil {
			err = errors.New("Nur für Teilnehmer")
			break
		}
		in.Code, err = a.client.connection().invitation()
		if err == nil {
			err = o.start(in, a.internet)
		}
	case "offer":
		err = o.invitePlayer(h, in)
	case "create", "join":
		if controller != (in.Op == "create") {
			err = errors.New("Controller erstellt das LAN, Teilnehmer verwenden einen Code")
		} else {
			err = o.start(in, a.internet)
		}
	case "stop":
		err = o.stop(a.internet)
	case "reinstall":
		if o.current == nil {
			err = errors.New("Kein aktives LAN")
			break
		}
		if in.MTU < 1280 || in.MTU > 1400 {
			err = errors.New("MTU muss zwischen 1280 und 1400 liegen")
			break
		}
		cfg := *o.current
		cfg.MTU = in.MTU
		cfg.Broadcast = in.Broadcast
		cfg.Latency = in.Latency
		// All guest grants were scoped to the previous instance. A new
		// identity prevents old participants from re-forming this network.
		if cfg.Host {
			cfg.Key = base64.StdEncoding.EncodeToString(randomBytes(32))
			cfg.Network = hex.EncodeToString(randomBytes(16))
		}
		request, e := cfg.forTransport(in.Transport)
		if e != nil {
			err = e
			break
		}
		if _, err = o.rpc(map[string]string{"op": "stop"}); err != nil {
			break
		}
		if cfg.Host {
			o.next = 2
			o.clearLinks()
		}
		if _, err = o.rpc(request); err != nil {
			o.close()
			break
		}
		o.current = &cfg
		o.diagnostics = nil
		o.offers.Clear()
		o.state.Guests = nil
		o.state.overlayResult = overlayResult{}
		if !cfg.Host {
			o.state.Transport = in.Transport
		}
		o.state.MTU = cfg.MTU
		o.state.Broadcast = cfg.Broadcast
		o.state.Latency = cfg.Latency
		err = o.prepare(a.internet)
	case "invite":
		code, err = o.invite(in)
	case "revoke":
		i := slices.IndexFunc(o.state.Guests, func(g guest) bool { return g.ID == in.ID })
		if !o.state.Hosting || i < 0 {
			err = errors.New("Unbekannte Einladung")
			break
		}
		if _, err = o.rpc(map[string]string{"op": "revoke", "guest": in.ID}); err == nil {
			o.offers.Range(func(k, v any) bool {
				if v.(eventOffer).guest == in.ID {
					o.offers.Delete(k)
				}
				return true
			})
			if l := o.links[in.ID]; l != nil {
				l.close()
				delete(o.links, in.ID)
			}
			o.state.Guests = slices.Delete(o.state.Guests, i, i+1)
		}
	default:
		err = errors.New("Unbekannte LAN-Aktion")
	}
	if o.conn == nil {
		_ = a.internet.excludeOverlay(netip.Prefix{})
	}
	if err != nil {
		o.serviceChecked = time.Time{}
	}
	registered := o.checkService()
	result := o.state
	result.Routes = map[string]*linkRoute{}
	result.Failed = map[string]bool{}
	for id, l := range o.links {
		result.Failed[id] = l.failed.Load()
		addr := result.Controller
		for _, g := range result.Guests {
			if g.ID == id {
				addr = g.Address
				break
			}
		}
		if route := l.route.Load(); route != nil {
			result.Routes[addr] = route
		}
	}
	result.Service = registered
	result.ServiceIssue = o.serviceIssue
	if result.Active && (o.diagnostics == nil || time.Since(o.diagnostics.checked) > 30*time.Second || !result.Hosting && !o.diagnostics.Event) {
		o.diagnostics = inspectLAN(result)
	}
	result.Checks = o.diagnostics
	result.Eligible = o.eligible(h)
	result.Invite = code
	respond(w, result, err)
}
