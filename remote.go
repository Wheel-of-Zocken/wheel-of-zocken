package main

import (
	"context"
	"crypto/ed25519"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/quic-go/quic-go"
	"github.com/quic-go/quic-go/http3"
)

const eventPrefix = "zockrad-event2."
const remoteSuffix = ".event.invalid"

var errDirect = errors.New("Kein Verbindungsweg erreichbar. UDP, HTTPS und Relay-Einstellungen prüfen und neuen Code anfordern.")
var errExpired = errors.New("Einladung abgelaufen. Bitte neuen Code anfordern.")

// Both endpoints derive separate short-lived TLS identities from a personal
// invitation. No public CA, server name lookup or system trust store is used.
func eventTLS(key string, host bool) (*tls.Config, error) {
	cfg := &tls.Config{MinVersion: tls.VersionTLS13, NextProtos: []string{http3.NextProtoH3}}
	roots := x509.NewCertPool()
	for _, server := range []bool{false, true} {
		role, usage := "guest", x509.ExtKeyUsageClientAuth
		if server {
			role, usage = "controller", x509.ExtKeyUsageServerAuth
		}
		priv := ed25519.NewKeyFromSeed(introKey(key, "event/"+role))
		template := &x509.Certificate{SerialNumber: big.NewInt(1), NotBefore: time.Unix(0, 0), NotAfter: time.Date(2100, 1, 1, 0, 0, 0, 0, time.UTC), DNSNames: []string{"controller.invalid"}, KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{usage}}
		der, e := x509.CreateCertificate(nil, template, template, priv.Public(), priv)
		if e != nil {
			return nil, e
		}
		cert, e := x509.ParseCertificate(der)
		if e != nil {
			return nil, e
		}
		if server == host {
			cfg.Certificates = []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: priv, Leaf: cert}}
		} else {
			roots.AddCert(cert)
		}
	}
	if host {
		cfg.ClientAuth = tls.RequireAndVerifyClientCert
		cfg.ClientCAs = roots
	} else {
		cfg.RootCAs = roots
		cfg.ServerName = "controller.invalid"
	}
	return cfg, nil
}

type eventSession struct {
	player  atomic.Pointer[string]
	link    *directLink
	server  *http3.Server
	socket  *net.UDPConn
	created time.Time
}

func (s *eventSession) close() {
	s.link.close()
	s.socket.Close()
	s.server.Close()
}
func (s *eventSession) serve(h *Host, key string) error {
	cfg, e := eventTLS(key, true)
	if e != nil {
		return e
	}
	sock, e := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if e != nil {
		return e
	}
	s.socket = sock
	mux := http.NewServeMux()
	mux.HandleFunc("POST /sync/internet", h.registerInternet)
	mux.Handle("/sync/lan", http.NotFoundHandler())
	events := h.handler()
	mux.Handle("/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/presence" {
			h.mu.Lock()
			id := h.E.Credentials[strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")]
			h.mu.Unlock()
			if id != "" {
				s.player.Store(&id)
			}
		}
		events.ServeHTTP(w, r)
	}))
	s.server = &http3.Server{TLSConfig: cfg, Handler: mux, MaxHeaderBytes: 16384}
	go s.server.Serve(sock)
	s.created = time.Now()
	s.link.start(key, netip.AddrPort{}, sock.LocalAddr().(*net.UDPAddr).Port)
	return nil
}
func (a *App) inviteEvent(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	h, live := a.host, a.live
	a.mu.Unlock()
	if h == nil || live == nil {
		respond(w, nil, errors.New("Zuerst das Event starten"))
		return
	}
	link, e := openPaths(!a.relayOff.Load())
	if e != nil {
		respond(w, nil, e)
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	for id, s := range a.remote {
		if s.link.failed.Load() || time.Since(s.created) > 24*time.Hour {
			s.close()
			delete(a.remote, id)
		}
	}
	if a.live != live || len(a.remote) >= 254 {
		link.close()
		respond(w, nil, errors.New("Einladung nicht möglich"))
		return
	}
	key := base64.RawURLEncoding.EncodeToString(randomBytes(32))
	link.policy = &a.relayOff
	link.parent = a.volunteer("")
	s := &eventSession{link: link}
	if e = s.serve(h, key); e != nil {
		link.close()
		respond(w, nil, e)
		return
	}
	if a.remote == nil {
		a.remote = map[string]*eventSession{}
	}
	a.remote[key] = s
	respond(w, fmt.Sprintf("%s%s.%d.%s", eventPrefix, key, s.created.Add(introWindow).Unix(), link.inviteAddress()), nil)
}

// The synthetic origin is scoped to one invitation. Never let a disconnected
// session send its player credential through the system proxy or DNS.
type eventTransport struct {
	sync.Mutex
	origin string
	client *http3.Transport
	link   *directLink
}

var internetEvents eventTransport

func isRemote(origin string) bool { return strings.HasSuffix(origin, remoteSuffix) }
func (t *eventTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if !isRemote(req.URL.Hostname()) {
		return http.DefaultTransport.RoundTrip(req)
	}
	t.Lock()
	tr, origin := t.client, t.origin
	t.Unlock()
	if tr == nil || "https://"+req.URL.Host != origin || req.URL.Scheme != "https" {
		return nil, errors.New("Event offline. Im LAN automatisch verbinden oder neuen Event-Code anfordern.")
	}
	return tr.RoundTrip(req)
}
func (t *eventTransport) disconnect() {
	t.Lock()
	defer t.Unlock()
	if t.client != nil {
		t.client.Close()
		t.link.close()
		t.client = nil
		t.origin = ""
	}
}
func (t *eventTransport) connect(ctx context.Context, code string) (string, error) {
	var expiry int64
	parts := strings.SplitN(strings.TrimPrefix(code, eventPrefix), ".", 3)
	if len(parts) != 3 {
		return "", errCandidate
	}
	raw, e := base64.RawURLEncoding.DecodeString(parts[0])
	target, buddy, public, err := invitationPaths(parts[2])
	if _, bad := fmt.Sscan(parts[1], &expiry); bad != nil || err != nil || e != nil || len(raw) != 32 {
		return "", errCandidate
	}
	origin := "https://" + hash(raw)[:32] + remoteSuffix
	t.Lock()
	defer t.Unlock()
	if t.origin == origin && t.client != nil && !t.link.failed.Load() {
		return origin, nil
	}
	if expiry < time.Now().Unix() || expiry > time.Now().Add(introWindow+time.Minute).Unix() {
		return "", errExpired
	}
	link, e := openPaths(public)
	if e != nil {
		return "", e
	}
	link.buddy = buddy
	return t.attach(ctx, link, target, parts[0], origin)
}
func (t *eventTransport) attach(ctx context.Context, link *directLink, target netip.AddrPort, key, origin string) (string, error) {
	cfg, e := eventTLS(key, false)
	if e != nil {
		link.close()
		return "", e
	}
	link.start(key, target, 0)
	for !link.ready.Load() {
		if link.failed.Load() {
			return "", errDirect
		}
		select {
		case <-ctx.Done():
			link.close()
			return "", ctx.Err()
		case <-time.After(50 * time.Millisecond):
		}
	}
	tr := &http3.Transport{TLSClientConfig: cfg, QUICConfig: &quic.Config{DisablePathMTUDiscovery: true, KeepAlivePeriod: 10 * time.Second}, Dial: func(ctx context.Context, _ string, tc *tls.Config, qc *quic.Config) (*quic.Conn, error) {
		return quic.DialAddr(ctx, link.local.LocalAddr().String(), tc, qc)
	}}
	if t.client != nil {
		t.client.Close()
		t.link.close()
	}
	t.origin, t.client, t.link = origin, tr, link
	return origin, nil
}

func (h *Host) registerInternet(w http.ResponseWriter, r *http.Request) {
	var in lanRequest
	if e := readBody(w, r, &in); e != nil {
		respond(w, nil, e)
		return
	}
	h.mu.Lock()
	id := h.E.Credentials[strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")]
	h.mu.Unlock()
	if id == "" || !validDevice(in.Device) || (in.Platform != "windows" && in.Platform != "darwin" && in.Platform != "linux") {
		http.Error(w, "", 403)
		return
	}
	p := h.transfer
	p.mu.Lock()
	defer p.mu.Unlock()
	if e := p.identity(); e != nil {
		respond(w, nil, e)
		return
	}
	s, e := p.snapshot(h, in.Platform)
	if e == nil {
		e = p.pair(s, in.Device)
	}
	respond(w, lanReply{Folder: s.ID, Bytes: s.Bytes, Controller: p.id}, e)
}

func (a *App) remoteCover(w http.ResponseWriter, r *http.Request) {
	l := a.client.connection()
	if !isRemote(l.Host) || l.Event != r.PathValue("event") || !aliasPattern.MatchString(r.PathValue("alias")) {
		http.NotFound(w, r)
		return
	}
	res, e := httpc.Get(l.Host + r.URL.Path)
	if e != nil {
		http.NotFound(w, r)
		return
	}
	defer res.Body.Close()
	data, e := io.ReadAll(io.LimitReader(res.Body, maxArtwork+1))
	if e != nil || res.StatusCode != 200 || len(data) > maxArtwork || artworkType(data) == "" {
		http.NotFound(w, r)
		return
	}
	serveArtwork(w, data)
}
