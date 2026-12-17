package main

import (
	"encoding/base64"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
	"time"

	"github.com/syncthing/syncthing/lib/connections"
	"github.com/syncthing/syncthing/lib/protocol"
)

func TestLANInviteValidation(t *testing.T) {
	good := overlayInvite{0, strings.Repeat("a", 32), base64.StdEncoding.EncodeToString(randomBytes(32)), "10.9.4.2", []string{"192.168.3.2:11010", "party.example.org:11010"}, time.Now().Unix() + 3600}
	if i, e := readOverlayInvite(good.encode()); e != nil || i.Address != good.Address {
		t.Fatal(i, e)
	}
	for _, change := range []func(*overlayInvite){
		func(i *overlayInvite) { i.Expires = 1 }, func(i *overlayInvite) { i.Key = "bad" },
		func(i *overlayInvite) { i.Address = "10.9.4.1" }, func(i *overlayInvite) { i.Address = "127.0.0.1" },
		func(i *overlayInvite) { i.Endpoints = []string{"http://example.org:21000"} },
		func(i *overlayInvite) { i.Endpoints = []string{"127.0.0.1:1234"} },
		func(i *overlayInvite) { i.Network = "../escape" },
	} {
		i := good
		change(&i)
		if _, e := readOverlayInvite(i.encode()); e == nil {
			t.Fatal("invalid invitation accepted")
		}
	}
}
func TestOverlayLocalOnly(t *testing.T) {
	a := App{}
	res := httptest.NewRecorder()
	a.overlayHandler(res, httptest.NewRequest(http.MethodPost, "/overlay", strings.NewReader(`{"Op":"status"}`)))
	if res.Code != 403 {
		t.Fatalf("remote management status %d", res.Code)
	}
}
func TestOverlayGuestLifecycle(t *testing.T) {
	p, err := openPreshare(t.TempDir())
	must(t, err)
	a := App{host: &Host{}, internet: p}
	c, helper := net.Pipe()
	defer helper.Close()
	o := &a.overlay
	o.conn = c
	o.decoder = json.NewDecoder(c)
	o.current = &overlayConfig{Host: true, Address: "10.10.11.1", Network: strings.Repeat("1", 32), Key: "host-only", Port: 11010, Op: "start"}
	started := make(chan overlayConfig, 1)
	o.state.Hosting = true
	o.state.Active = true
	o.next = 2
	secret := base64.StdEncoding.EncodeToString(randomBytes(32))
	go func() {
		dec := json.NewDecoder(helper)
		enc := json.NewEncoder(helper)
		for {
			var op overlayConfig
			if dec.Decode(&op) != nil {
				return
			}
			if op.Op == "start" {
				started <- op
			}
			if op.Op == "status" {
				_ = enc.Encode(overlayResult{Running: true})
				continue
			}
			if op.Op == "invite" {
				_ = enc.Encode(map[string]string{"key": secret})
			} else {
				_ = enc.Encode(map[string]string{})
			}
		}
	}()
	post := func(in overlayInput) overlayState {
		b, _ := json.Marshal(in)
		req := httptest.NewRequest(http.MethodPost, "/overlay", strings.NewReader(string(b)))
		req.RemoteAddr = "127.0.0.1:1234"
		res := httptest.NewRecorder()
		a.overlayHandler(res, req)
		if res.Code != 200 || strings.Contains(res.Body.String(), "host-only") {
			t.Fatalf("unexpected reply status %d", res.Code)
		}
		var state overlayState
		must(t, json.Unmarshal(res.Body.Bytes(), &state))
		return state
	}
	s := post(overlayInput{Op: "invite", Name: "Eva", Hours: 4, Endpoint: "party.example.org"})
	invite, e := readOverlayInvite(s.Invite)
	must(t, e)
	if invite.Address != "10.10.11.2" || invite.Key != secret || len(s.Guests) != 1 {
		t.Fatal("wrong guest")
	}
	if post(overlayInput{Op: "status"}).Invite != "" {
		t.Fatal("invitation exposed again")
	}
	if s = post(overlayInput{Op: "revoke", ID: s.Guests[0].ID}); len(s.Guests) != 0 {
		t.Fatal("guest remained")
	}
	a.host.overlay = o
	a.host.E = Event{ID: "event", Phase: "lobby", Players: []Player{{Name: "Ella", ID: "abc"}}}
	l := Link{ID: "abc", Event: "event"}
	pub, err := l.publicKey()
	must(t, err)
	a.host.E.LANKeys = map[string][]byte{"abc": pub}
	srv := httptest.NewServer(a.host.handler())
	defer srv.Close()
	l.Host = srv.URL
	s = post(overlayInput{Op: "offer", ID: l.ID, Hours: 1, Endpoint: "party.example.org"})
	if s.Invite != "" || len(s.Eligible) > 0 || len(s.Guests) != 1 {
		t.Fatal("unexpected direct invitation")
	}
	code, err := l.invitation()
	must(t, err)
	invite, err = readOverlayInvite(code)
	must(t, err)
	if len(invite.Endpoints) != 1 || invite.Endpoints[0] != "party.example.org:11010" {
		t.Fatal("explicit endpoint lost")
	}
	if invite.Key != secret {
		t.Fatal("wrong guest key")
	}
	other := l
	other.LANSecret = [32]byte(randomBytes(32))
	if _, err = other.invitation(); err == nil {
		t.Fatal("other device opened invitation")
	}
	post(overlayInput{Op: "revoke", ID: s.Guests[0].ID})
	if _, err = l.invitation(); err == nil {
		t.Fatal("revoked offer still available")
	}
	o.current.Address = "127.0.0.1" // exercise the adapter check on loopback
	old := *o.current
	post(overlayInput{Op: "reinstall", MTU: 1360})
	select {
	case req := <-started:
		if req.Network == old.Network || req.Key == old.Key || req.Network != o.current.Network || req.Key != o.current.Key {
			t.Fatal("helper and controller must rotate the host identity together")
		}
	default:
		t.Fatal("missing start request")
	}
	if post(overlayInput{Op: "stop"}).Active || o.conn != nil {
		t.Fatal("network still active")
	}
}
func TestOverlayExcludedFromSyncthing(t *testing.T) {
	p, e := openPreshare(t.TempDir())
	must(t, e)
	must(t, p.identity())
	d := protocol.NewDeviceID([]byte("player"))
	p.lan = map[string]internetShare{"test": {ID: "test", Mode: "receiveonly", Devices: []string{d.String()}}}
	p.overlay = netip.MustParsePrefix("10.8.9.0/24")
	cfg, e := p.configuration()
	must(t, e)
	device, _, ok := cfg.Device(d)
	if !ok || connections.IsAllowedNetwork("10.8.9.12:22000", device.AllowedNetworks) || !connections.IsAllowedNetwork("192.168.0.1:22000", device.AllowedNetworks) || !connections.IsAllowedNetwork("[::1]:22000", device.AllowedNetworks) {
		t.Fatal(device.AllowedNetworks)
	}
}

func TestOverlayPreparesBroadcastBeforeReturning(t *testing.T) {
	client, helper := net.Pipe()
	defer helper.Close()
	o := overlay{conn: client, decoder: json.NewDecoder(client), current: &overlayConfig{Broadcast: true}}
	defer o.close()
	go func() {
		dec, enc := json.NewDecoder(helper), json.NewEncoder(helper)
		for _, route := range []string{"pending", "route"} {
			var msg overlayInput
			if dec.Decode(&msg) != nil || msg.Op != "status" {
				helper.Close()
				return
			}
			_ = enc.Encode(overlayResult{Running: true, Routing: route})
		}
	}()
	must(t, o.prepare(&preshare{}))
	if o.state.Routing != "route" {
		t.Fatal("returned before broadcast routing was ready")
	}
}

func TestGuestTransportSelection(t *testing.T) {
	cfg := overlayConfig{Endpoints: []string{"udp://a:1111", "tcp://a:1111", "udp://b:2222", "tcp://b:2222"}}
	for mode, want := range map[string]string{
		"":    "udp://a:1111,tcp://a:1111,udp://b:2222,tcp://b:2222",
		"udp": "udp://a:1111,udp://b:2222",
		"tcp": "tcp://a:1111,tcp://b:2222",
	} {
		request, err := cfg.forTransport(mode)
		if err != nil || strings.Join(request.Endpoints, ",") != want {
			t.Fatal(mode, request.Endpoints, err)
		}
	}
	if _, err := cfg.forTransport("bad"); err == nil {
		t.Fatal("invalid transport accepted")
	}
}

func TestLostAdapterClearsSession(t *testing.T) {
	for _, dead := range []bool{false, true} {
		c, d := net.Pipe()
		o := overlay{conn: c, decoder: json.NewDecoder(c), current: &overlayConfig{Address: "192.0.2.240"}, missingSince: time.Now().Add(-10 * time.Second)}
		o.state.Active = true
		o.offers.Store("test", eventOffer{})
		if dead {
			d.Close()
		} else {
			go func() {
				defer d.Close()
				var v overlayInput
				_ = json.NewDecoder(d).Decode(&v)
				_ = json.NewEncoder(d).Encode(overlayResult{Running: true})
			}()
		}
		p := preshare{overlay: netip.MustParsePrefix("10.2.3.0/24")}
		o.checkSession(&p)
		_, retained := o.offers.Load("test")
		if p.overlay.IsValid() || o.state.Active || o.conn != nil || o.current != nil || o.state.Error == "" || retained {
			t.Fatal("failed session still advertised", dead)
		}
	}
}

func TestInternetEndpointClassification(t *testing.T) {
	for _, s := range []string{"192.168.1.1:11010", "10.2.3.4:11010", "100.64.1.2:1111", "127.0.0.1:11010", "host.local:11010", "bad"} {
		if internetEndpoint(s) {
			t.Error("not publicly routable", s)
		}
	}
	if !internetEndpoint("party.example.org:11010") {
		t.Fatal("hostname rejected")
	}
}

func TestDirectInviteWindow(t *testing.T) {
	i := overlayInvite{DirectUntil: time.Now().Add(introWindow).Unix(), Expires: time.Now().Add(4 * time.Hour).Unix(), Network: strings.Repeat("a", 32), Key: base64.StdEncoding.EncodeToString(randomBytes(32)), Address: "10.9.4.2", Endpoints: []string{"192.0.2.1:12345,off,-"}}
	_, err := readOverlayInvite(i.encode())
	must(t, err)
	i.Endpoints[0] = "127.0.0.1:12345,off,-"
	if _, err = readOverlayInvite(i.encode()); err == nil {
		t.Fatal("accepted loopback")
	}
	i.Endpoints[0] = "192.0.2.1:12345,off,-"
	i.DirectUntil = time.Now().Add(-time.Minute).Unix()
	if _, err = readOverlayInvite(i.encode()); err != errExpired {
		t.Fatal("accepted stale introduction", err)
	}
}
