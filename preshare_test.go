package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// Run with the portable Syncthing executable on PATH to exercise real pairing.
func TestInternetPreload(t *testing.T) {
	if _, e := exec.LookPath("syncthing"); e != nil {
		t.Skip("portable Syncthing unavailable")
	}
	senderCache, receiverCache := t.TempDir(), t.TempDir()
	sender, _ := openPreshare(senderCache)
	receiver, _ := openPreshare(receiverCache)
	t.Cleanup(sender.stopLocked)
	t.Cleanup(receiver.stopLocked)
	for _, p := range []*preshare{sender, receiver} {
		if err := p.identity(); err != nil {
			t.Fatal(err)
		}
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
	c := Client{cache: receiverCache, internet: receiver, verified: map[string]bool{}}
	// Explicitly route this test on loopback. CI hosts need no multicast or external relay.
	if os.Getenv("WOZ_TEST_DISCOVERY") == "" {
		routeLocalTest(t, receiver, sender)
	}
	deadline := time.Now().Add(4 * time.Minute)
	for c.fetch(id, nil) != nil {
		if time.Now().After(deadline) {
			t.Fatal("Syncthing transfer timed out")
		}
		time.Sleep(500 * time.Millisecond)
	}
	var connections struct {
		Connections map[string]struct{ Type string }
	}
	if err := receiver.query(t.Context(), "system/connections", &connections); err != nil {
		t.Fatal(err)
	}
	t.Log("transport:", connections.Connections[sender.id].Type)
	endpoint := sender.api
	third, err := openPreshare(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err = third.identity(); err != nil {
		t.Fatal(err)
	}
	if err := sender.pair(sender.settings.Shares[0], third.id); err != nil || endpoint != sender.api {
		t.Fatalf("adding a peer interrupted active shares: %v", err)
	}
	dst := receiver.folder(receiver.settings.Shares[0])
	if _, e = os.Stat(filepath.Join(dst, "secret-event.json")); !os.IsNotExist(e) {
		t.Fatal("unrelated file shared")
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

func routeLocalTest(t *testing.T, receiver, sender *preshare) {
	t.Helper()
	until := time.Now().Add(20 * time.Second)
	for time.Now().Before(until) {
		req, _ := http.NewRequest("GET", sender.api+"/rest/system/status", nil)
		req.Header.Set("X-API-Key", sender.key)
		res, e := http.DefaultClient.Do(req)
		if e == nil {
			var status struct {
				ConnectionServiceStatus map[string]struct{ LANAddresses []string }
			}
			_ = json.NewDecoder(res.Body).Decode(&status)
			res.Body.Close()
			for _, address := range status.ConnectionServiceStatus["tcp://:0"].LANAddresses {
				u, e := url.Parse(address)
				if e != nil || u.Port() == "" {
					continue
				}
				data, _ := json.Marshal(map[string][]string{"addresses": {"tcp://" + net.JoinHostPort("127.0.0.1", u.Port())}})
				req, _ = http.NewRequest("PATCH", receiver.api+"/rest/config/devices/"+sender.id, bytes.NewReader(data))
				req.Header.Set("X-API-Key", receiver.key)
				res, e = http.DefaultClient.Do(req)
				if e != nil {
					break
				}
				res.Body.Close()
				if res.StatusCode == 200 {
					return
				}
			}
		}
		time.Sleep(200 * time.Millisecond)
	}
	t.Fatal("cannot configure loopback integration route")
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
