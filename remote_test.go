package main

import (
	"context"
	"fmt"
	"net"
	"net/http/httptest"
	"net/netip"
	"os"
	"runtime"
	"testing"
	"time"
)

func testLink(t *testing.T) *directLink {
	udp := func() *net.UDPConn {
		s, e := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
		must(t, e)
		return s
	}
	wire := udp()
	return &directLink{wire: wire, local: udp(), external: wire.LocalAddr().(*net.UDPAddr).AddrPort(), skipDirectory: true}
}
func TestDirectEvent(t *testing.T) { joinAndPreload(t, false) }
func TestRelayedEvent(t *testing.T) {
	if os.Getenv("ZOCKRAD_TEST_RELAY") == "" {
		t.Skip("live test")
	}
	joinAndPreload(t, true)
}
func joinAndPreload(t *testing.T, relay bool) {
	h, e := preparedHost(t.TempDir(), t.TempDir())
	must(t, e)
	sender, _ := openPreshare(t.TempDir())
	receiver, _ := openPreshare(t.TempDir())
	for _, p := range []*preshare{sender, receiver} {
		cleanupTestSync(t, p)
		must(t, p.identity())
		loopbackTransport(p)
	}
	receiver.addresses = map[string]string{sender.id: fmt.Sprintf("tcp://127.0.0.1:%d", sender.engine.port)}
	sender.addresses = map[string]string{receiver.id: fmt.Sprintf("tcp://127.0.0.1:%d", receiver.engine.port)}
	h.transfer = sender
	s := eventSession{link: testLink(t)}
	guest := testLink(t)
	if relay {
		s.link.external, guest.external = netip.AddrPort{}, netip.AddrPort{}
		s.link.public, guest.public = true, true
	}
	key := token()
	must(t, s.serve(h, key))
	defer s.close()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	origin := "https://test" + remoteSuffix
	internetEvents.Lock()
	_, e = internetEvents.attach(ctx, guest, s.link.external, key, origin)
	internetEvents.Unlock()
	must(t, e)
	defer internetEvents.disconnect()
	l := Link{Host: origin, Credential: token(), Name: "Ada"}
	must(t, call("POST", origin+"/join", "", l, &l.ID))
	if relay {
		awaitPath(t, "public", s.link, guest)
	}
	if l.ID == "" || !l.matches(origin) {
		t.Fatal("missing seat")
	}
	var v View
	must(t, call("GET", origin+"/event?platform="+runtime.GOOS, l.Credential, nil, &v))
	if len(v.Games) == 0 {
		t.Fatal("no catalog")
	}
	c := Client{cache: t.TempDir(), internet: receiver}
	must(t, c.connectLAN(l, runtime.GOOS, v.Games))
	if len(sender.settings.Shares) != 1 || len(receiver.settings.Shares) != 1 {
		t.Fatal("no pairing")
	}
	internetEvents.disconnect()
	if l.matches(origin) {
		t.Fatal("closed event reachable")
	}
	lan := httptest.NewServer(h.handler())
	defer lan.Close()
	if !l.matches(lan.URL) {
		t.Fatal("identity lost")
	}
	deadline := time.Now().Add(35 * time.Second)
	for {
		row := receiver.progress(receiver.settings.Shares[0])
		if row.Have > 0 && row.Have == row.Total {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal(row)
		}
		time.Sleep(250 * time.Millisecond)
	}
}
