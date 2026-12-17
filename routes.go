package main

import (
	"net"
	"net/http"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// A relay-only invitation is still useful on networks that block STUN.
func openPaths(public bool) (*directLink, error) {
	l, err := openDirect()
	if err != nil {
		if !public {
			return nil, err
		}
		wire, e := net.ListenUDP("udp4", nil)
		if e != nil {
			return nil, e
		}
		local, e := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
		if e != nil {
			wire.Close()
			return nil, e
		}
		l = &directLink{wire: wire, local: local}
	}
	l.public = public
	return l, nil
}
func (l *directLink) inviteAddress() string {
	endpoint, mode, buddy := "-", "off", "-"
	if l.external.IsValid() {
		endpoint = l.external.String()
	}
	if l.publicAllowed() {
		mode = "on"
	}
	if l.parent != nil {
		if r := l.parent.route.Load(); r != nil && r.Kind == "direct" {
			buddy = r.addr.String()
		}
	}
	return strings.Join([]string{endpoint, mode, buddy}, ",")
}
func invitationPaths(s string) (addr, buddy netip.AddrPort, public bool, err error) {
	f := strings.Split(s, ",")
	if len(f) != 3 || f[1] != "on" && f[1] != "off" {
		err = errCandidate
		return
	}
	public = f[1] == "on"
	for i, dst := range map[int]*netip.AddrPort{0: &addr, 2: &buddy} {
		if f[i] == "-" && (i == 2 || public) {
			continue
		}
		a, e := netip.ParseAddrPort(f[i])
		if e != nil || !a.Addr().Is4() || !internetEndpoint(f[i]) {
			err = errCandidate
			return
		}
		*dst = a
	}
	return
}
func (t *eventTransport) route() *linkRoute {
	t.Lock()
	defer t.Unlock()
	if t.link == nil {
		return nil
	}
	return t.link.route.Load()
}

// Called with App.mu held. Never chain relays.
func (a *App) volunteer(exclude string) *directLink {
	var best *directLink
	ms := 1e6
	for _, s := range a.remote {
		id := s.player.Load()
		if id == nil || *id == exclude {
			continue
		}
		l := s.link
		if r := l.route.Load(); r != nil && r.Kind == "direct" && r.MS < ms && !l.failed.Load() && internetEndpoint(r.addr.String()) && time.Since(s.created) < 24*time.Hour {
			ms = r.MS
			best = l
		}
	}
	return best
}
func (a *App) relayPolicy(w http.ResponseWriter, r *http.Request) {
	var in struct{ Disabled bool }
	if e := readBody(w, r, &in); e != nil {
		respond(w, nil, e)
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.host == nil {
		http.Error(w, "Nur für die Regie", 403)
		return
	}
	path := filepath.Join(a.client.cache, "disable-public-relays")
	var err error
	if in.Disabled {
		err = os.WriteFile(path, []byte("off"), 0600)
	} else {
		err = os.Remove(path)
		if os.IsNotExist(err) {
			err = nil
		}
	}
	if err == nil {
		a.relayOff.Store(in.Disabled)
	}
	respond(w, true, err)
}
