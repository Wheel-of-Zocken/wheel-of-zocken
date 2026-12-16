package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/syncthing/syncthing/lib/protocol"
)

func TestNASPairing(t *testing.T) {
	cache := t.TempDir()
	p, err := openPreshare(cache)
	must(t, err)
	must(t, p.identity())
	loopbackTransport(p)
	t.Cleanup(func() {
		p.stopLocked()
		if runtime.GOOS == "windows" {
			// Windows may keep the scan directory open briefly after Stop.
			// Limit retries to this test's own temporary cache.
			until := time.Now().Add(30 * time.Second)
			for {
				runtime.GC() // Finalize any retained directory handles from the scanner.
				err := os.RemoveAll(cache)
				if err == nil {
					return
				}
				if time.Now().After(until) {
					t.Fatal(err)
				}
				time.Sleep(100 * time.Millisecond)
			}
		}
	})
	data := []byte("event block")
	id := hash(data)
	h := &Host{storage: t.TempDir(), E: Event{ID: "event", Games: []Game{{Packages: map[string]Package{runtime.GOOS: {Chunks: []string{id}}}}}}}
	must(t, os.WriteFile(filepath.Join(h.storage, id), data, 0600))
	device := protocol.NewDeviceID([]byte("stock Syncthing NAS"))
	req := nasRequest{Op: "add", Device: device.String(), Platform: runtime.GOOS}
	if p.configureNAS(h, req) == nil {
		t.Fatal("missing LAN address")
	}
	req.Address = "127.0.0.1"
	must(t, p.configureNAS(h, req))
	cfg, err := p.configuration()
	must(t, err)
	d, _, ok := cfg.Device(device)
	if !ok || strings.Join(d.Addresses, ",") != "tcp://127.0.0.1:22000" || cfg.Options.GlobalAnnEnabled || cfg.Options.RelaysEnabled {
		t.Fatal("expected LAN only", d.Addresses)
	}
	// Do not reconfigure and tear down the folder while its first scan
	// still holds a directory handle on Windows. Verify the actual block.
	deadline := time.Now().Add(20 * time.Second)
	for {
		f, ok, e := p.engine.app.Internals.GlobalFileInfo(p.settings.NAS[0].Share.ID, id)
		if e == nil && ok && f.Size == int64(len(data)) {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("NAS block not indexed: %v", e)
		}
		time.Sleep(100 * time.Millisecond)
	}
	req.Internet = true
	must(t, p.configureNAS(h, req))
	cfg, err = p.configuration()
	must(t, err)
	d, _, ok = cfg.Device(device)
	if !ok || !cfg.Options.GlobalAnnEnabled || !cfg.Options.RelaysEnabled || !strings.Contains(strings.Join(d.Addresses, ","), "dynamic") {
		t.Fatal("missing NAS discovery")
	}
	row := p.nasStatus(h).Rows[0]
	if !row.Current || !strings.HasPrefix(row.Invite, "woz1/"+runtime.GOOS+"/"+device.String()+"/"+row.Share.ID+"/") || strings.Contains(row.Invite, req.Address) {
		t.Fatal("invalid invitation")
	}
	restored, err := openPreshare(cache)
	must(t, err)
	if len(restored.settings.NAS) != 1 {
		t.Fatal("NAS lost after restart")
	}
	h.E.Games = nil
	if p.nasStatus(h).Rows[0].Current {
		t.Fatal("stale snapshot marked current")
	}
	must(t, p.configureNAS(h, nasRequest{Op: "remove", Folder: row.Share.ID, Device: req.Device}))
	if p.active() || len(p.settings.NAS) != 0 {
		t.Fatal("NAS still active")
	}
}
func TestNASAddresses(t *testing.T) {
	for _, s := range []string{"http://nas", "user@nas", "nas:65536", "nas:0", "nas/something", "nas?q=1"} {
		if _, e := nasAddress(s); e == nil {
			t.Errorf("accepted %q", s)
		}
	}
	for s, want := range map[string]string{"nas": "tcp://nas:22000", "::1": "tcp://[::1]:22000", "[::1]:23000": "tcp://[::1]:23000"} {
		if a, e := nasAddress(s); a != want || e != nil {
			t.Errorf("%s -> %s %v", s, a, e)
		}
	}
}
