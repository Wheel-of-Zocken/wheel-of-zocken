package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/syncthing/syncthing/lib/config"
)

// Hermetic tests still negotiate TLS, send indexes and transfer blocks over
// real TCP connections. External discovery is an explicit integration run.
func loopbackTransport(p *preshare) {
	p.engine.configureTransport = func(cfg *config.Configuration) {
		o := &cfg.Options
		o.RawListenAddresses = []string{fmt.Sprintf("tcp://127.0.0.1:%d", p.engine.port)}
		o.NATEnabled = false
		o.GlobalAnnEnabled = false
		o.RelaysEnabled = false
		o.ReconnectIntervalS = 5
		for i := range cfg.Devices {
			cfg.Devices[i].AllowedNetworks = []string{"127.0.0.0/8"}
		}
	}
}

// Only pass test-owned temporary caches, including the moved download folder.
func cleanupTestSync(t *testing.T, p *preshare) {
	t.Helper()
	t.Cleanup(func() {
		p.stopLocked()
		if p.downloads != "" {
			if err := removeSyncedTree(p.downloads); err != nil {
				t.Error(err)
			}
		}
		if err := removeSyncedTree(p.root); err != nil {
			t.Error(err)
		}
	})
}

func TestInternetPreload(t *testing.T) {
	senderCache, receiverCache := t.TempDir(), t.TempDir()
	sender, _ := openPreshare(senderCache)
	receiver, _ := openPreshare(receiverCache)
	cleanupTestSync(t, sender)
	cleanupTestSync(t, receiver)
	for _, p := range []*preshare{sender, receiver} {
		if err := p.identity(); err != nil {
			t.Fatal(err)
		}
	}
	if os.Getenv("WOZ_TEST_DISCOVERY") == "" {
		loopbackTransport(sender)
		loopbackTransport(receiver)
		receiver.addresses = map[string]string{sender.id: fmt.Sprintf("tcp://127.0.0.1:%d", sender.engine.port)}
		sender.addresses = map[string]string{receiver.id: fmt.Sprintf("tcp://127.0.0.1:%d", receiver.engine.port)}
	}
	storage := t.TempDir()
	data := []byte("synthetic encrypted chunk")
	id := hash(data)
	if err := os.WriteFile(filepath.Join(storage, id), data, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(storage, "secret-event.json"), []byte("private"), 0600); err != nil {
		t.Fatal(err)
	}
	h := &Host{storage: storage, E: Event{ID: "test", Games: []Game{{Packages: map[string]Package{runtime.GOOS: {Chunks: []string{id}}}}}}}
	invitation, e := sender.offer(h, "woz1/"+runtime.GOOS+"/"+receiver.id)
	if e != nil {
		t.Fatal(e)
	}
	if e = receiver.accept(invitation); e != nil {
		t.Fatal(e)
	}
	cfg, err := receiver.configuration()
	must(t, err)
	opts := cfg.Options
	if !opts.IsStunDisabled() || !opts.NATEnabled || !opts.RelaysEnabled || !opts.GlobalAnnEnabled {
		t.Fatal("expected WAN discovery, mapping and relays with STUN disabled")
	}
	c := Client{cache: receiverCache, internet: receiver, verified: map[string]bool{}}
	deadline := time.Now().Add(4 * time.Minute)
	for c.fetch(id) != nil {
		if time.Now().After(deadline) {
			t.Fatal("Syncthing transfer timed out")
		}
		time.Sleep(500 * time.Millisecond)
	}
	engine := sender.engine.app
	third, err := openPreshare(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err = third.identity(); err != nil {
		t.Fatal(err)
	}
	if err := sender.pair(sender.settings.Shares[0], third.id); err != nil || engine != sender.engine.app {
		t.Fatalf("adding a peer interrupted active shares: %v", err)
	}
	dst := receiver.folder(receiver.settings.Shares[0])
	if _, e = os.Stat(filepath.Join(dst, "secret-event.json")); !os.IsNotExist(e) {
		t.Fatal("unrelated file shared")
	}
	receiver.settings.Enabled = false
	must(t, receiver.save())
	if receiver.engine.app != nil {
		t.Fatal("pause left the transfer service running")
	}
	receiver.settings.Enabled = true
	must(t, receiver.save())
	if receiver.engine.app == nil {
		t.Fatal("resume did not start the service")
	}
	receiver.stopLocked()
	restored, e := openPreshare(receiverCache)
	if e != nil || !restored.settings.Enabled {
		t.Fatal("pairing lost", e)
	}
	if ok, e := restored.importBlock(id, filepath.Join(t.TempDir(), id), make([]byte, 128)); !ok || e != nil {
		t.Fatal("offline cache miss")
	}
	if e = os.WriteFile(filepath.Join(dst, id), []byte("bad"), 0600); e != nil {
		t.Fatal(e)
	}
	if ok, _ := restored.importBlock(id, filepath.Join(t.TempDir(), id), make([]byte, 128)); ok {
		t.Fatal("corrupt preload accepted")
	}
	if e = restored.accept(strings.Replace(invitation, receiver.settings.Shares[0].ID, "../elsewhere", 1)); e == nil {
		t.Fatal("accepted invalid folder")
	}
}

func TestPreshareCodes(t *testing.T) {
	id := "UW3VUDC-WMSY3R7-4DMUQI3-JUV7GFN-E3OE2NI-BDY5DGU-KBQ6M5M-MMONHAZ"
	if !validDevice(id) || validDevice("A"+id[1:]) {
		t.Fatal("device checksum")
	}
	p, _ := openPreshare(t.TempDir())
	for _, code := range []string{"woz1", fmt.Sprintf("woz1/%s/%s/../x/1", runtime.GOOS, id), fmt.Sprintf("woz1/%s/%s/%s/-1", runtime.GOOS, id, hash(nil))} {
		if p.accept(code) == nil {
			t.Fatalf("invalid invitation accepted: %s", code)
		}
	}
}
