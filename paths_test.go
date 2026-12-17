package main

import (
	"net"
	"net/http/httptest"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func awaitPath(t *testing.T, kind string, links ...*directLink) {
	t.Helper()
	until := time.Now().Add(18 * time.Second)
	for time.Now().Before(until) {
		ok := true
		for _, l := range links {
			r := l.route.Load()
			if r == nil || r.Kind != kind {
				ok = false
			}
		}
		if ok {
			return
		}
		time.Sleep(30 * time.Millisecond)
	}
	for _, l := range links {
		t.Log(l.route.Load())
	}
	t.Fatal("no shared path", kind)
}
func echoLink(t *testing.T, host, guest *directLink, server *net.UDPConn) {
	t.Helper()
	client := testPacketSocket(t)
	b := make([]byte, 1500)
	server.SetDeadline(time.Now().Add(3 * time.Second))
	client.SetDeadline(time.Now().Add(3 * time.Second))
	text := string(randomBytes(1300))
	_, e := client.WriteToUDP([]byte(text), guest.local.LocalAddr().(*net.UDPAddr))
	must(t, e)
	n, addr, e := server.ReadFromUDP(b)
	must(t, e)
	if addr.String() != host.local.LocalAddr().String() || string(b[:n]) != text {
		t.Fatal("modified payload")
	}
	_, e = server.WriteToUDP(b[:n], addr)
	must(t, e)
	n, _, e = client.ReadFromUDP(b)
	must(t, e)
	if string(b[:n]) != text {
		t.Fatal("echo mismatch")
	}
}
func testPacketSocket(t *testing.T) *net.UDPConn {
	s, e := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	must(t, e)
	t.Cleanup(func() { s.Close() })
	return s
}
func TestParticipantPath(t *testing.T) {
	parent, volunteer := testLink(t), testLink(t)
	pair := token()
	parent.start(pair, netip.AddrPort{}, testPacketSocket(t).LocalAddr().(*net.UDPAddr).Port)
	volunteer.start(pair, parent.external, 0)
	defer parent.close()
	defer volunteer.close()
	awaitPath(t, "direct", parent, volunteer)
	host, guest := testLink(t), testLink(t)
	host.parent = parent
	guest.buddy = volunteer.external
	key := token()
	server := testPacketSocket(t)
	blackhole := testPacketSocket(t).LocalAddr().(*net.UDPAddr).AddrPort()
	host.start(key, blackhole, server.LocalAddr().(*net.UDPAddr).Port)
	guest.start(key, blackhole, 0)
	defer host.close()
	defer guest.close()
	awaitPath(t, "participant", host, guest)
	echoLink(t, host, guest, server)
	// Make the actual UDP endpoint reachable. A valid probe should migrate
	// the loopback transport in place, without a new invitation.
	probe := heartbeat(introKey(key, "probe/guest"), 0, 0, [8]byte(randomBytes(8)))
	guest.wire.WriteToUDPAddrPort(probe, host.external)
	awaitPath(t, "direct", host, guest)
	echoLink(t, host, guest, server)
}
func TestPublicPath(t *testing.T) {
	if os.Getenv("ZOCKRAD_TEST_RELAY") == "" {
		t.Skip("live test")
	}
	h, g := testLink(t), testLink(t)
	var off atomic.Bool
	h.policy = &off
	h.public, g.public = true, true
	h.external, g.external = netip.AddrPort{}, netip.AddrPort{}
	s := testPacketSocket(t)
	key := token()
	h.start(key, netip.AddrPort{}, s.LocalAddr().(*net.UDPAddr).Port)
	g.start(key, netip.AddrPort{}, 0)
	defer h.close()
	defer g.close()
	awaitPath(t, "public", h, g)
	echoLink(t, h, g, s)
	time.Sleep(10 * time.Second)
	awaitPath(t, "public", h, g)
	t.Log(h.route.Load(), g.route.Load())
	echoLink(t, h, g, s)
	off.Store(true)
	time.Sleep(time.Second)
	if h.route.Load() != nil {
		t.Fatal("policy ignored")
	}
}

func TestInvitationPaths(t *testing.T) {
	for _, s := range []string{"-,off,-", "192.0.2.1:1234,on,127.0.0.1:1234", "example.org:8080,on,-", "-,maybe,-", "-,on,-,extra"} {
		if _, _, _, e := invitationPaths(s); e == nil {
			t.Errorf("accepted %q", s)
		}
	}
	for _, s := range []string{"-,on,-", "192.0.2.1:1234,on,192.0.2.2:2345", "192.0.2.1:1234,off,-"} {
		_, _, _, e := invitationPaths(s)
		must(t, e)
	}
}
func TestAssistCapability(t *testing.T) {
	key := assistKey(randomBytes(32))
	frame := key.seal([]byte("test"))
	if data, ok := key.open(frame); !ok || string(data) != "test" {
		t.Fatal("invalid payload")
	}
	if _, ok := assistKey(randomBytes(32)).open(frame); ok {
		t.Fatal("accepted other invitation")
	}
	frame[len(frame)-1] ^= 1
	if _, ok := key.open(frame); ok {
		t.Fatal("accepted changed packet")
	}
}

func TestRelayPolicy(t *testing.T) {
	a := &App{client: &Client{cache: t.TempDir()}}
	change := func(body string) int {
		rec := httptest.NewRecorder()
		a.relayPolicy(rec, httptest.NewRequest("POST", "/relay-policy", strings.NewReader(body)))
		return rec.Code
	}
	if change(`{"Disabled":true}`) != 403 {
		t.Fatal("participant changed policy")
	}
	a.host = &Host{}
	link := &directLink{public: true, policy: &a.relayOff}
	if change(`{"Disabled":true}`) != 200 || link.publicAllowed() {
		t.Fatal("disable failed")
	}
	path := filepath.Join(a.client.cache, "disable-public-relays")
	_, err := os.Stat(path)
	must(t, err)
	if change(`{"Disabled":false}`) != 200 || !link.publicAllowed() {
		t.Fatal("enable failed")
	}
	if _, err = os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("disable flag still saved")
	}
}
