package main

import (
	"bufio"
	"context"
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"net"
	"strings"
	"sync"
	"testing"
)

func TestLANBrokerRejectsUntrustedRequests(t *testing.T) {
	pub, key, err := ed25519.GenerateKey(nil)
	must(t, err)
	s := installedLAN{Owner: hex.EncodeToString(pub), Version: "1.0.0", Digest: hash([]byte("fixture"))}
	attempt := func(sign func(string) serviceRequest) string {
		c, d := net.Pipe()
		defer c.Close()
		done := make(chan error, 1)
		go func() { defer d.Close(); done <- s.handle(context.Background(), d, new(sync.Mutex)) }()
		nonce, err := bufio.NewReader(c).ReadString('\n')
		must(t, err)
		req := sign(strings.TrimSpace(nonce))
		must(t, json.NewEncoder(c).Encode(req))
		if err = <-done; err == nil {
			t.Fatal("untrusted request accepted")
		}
		return err.Error()
	}
	var old serviceRequest
	if attempt(func(ch string) serviceRequest {
		old = serviceRequest{Port: 1, Nonce: hash(nil), Digest: s.Digest}
		old.Signature = ed25519.Sign(key, signMessage(ch, old))
		return old
	}) != "Falsche Version" {
		t.Fatal("valid owner not recognized")
	}
	if attempt(func(string) serviceRequest { return old }) != "Unbekanntes Profil" {
		t.Fatal("replay")
	}
	if attempt(func(ch string) serviceRequest {
		old.Signature = ed25519.Sign(key, signMessage(ch, old))
		old.Port = 22
		return old
	}) != "Unbekanntes Profil" {
		t.Fatal("tampered command")
	}
	if attempt(func(ch string) serviceRequest {
		in := serviceRequest{Size: 1, Manifest: []byte("{}")}
		in.Signature = ed25519.Sign(key, signMessage(ch, in))
		return in
	}) == "Unbekanntes Profil" {
		t.Fatal("did not reach release signature check")
	}
}

func TestLANBrokerHeartbeat(t *testing.T) {
	pub, key, err := ed25519.GenerateKey(nil)
	must(t, err)
	s := installedLAN{Owner: hex.EncodeToString(pub), Digest: hash([]byte("binary"))}
	var adapter sync.Mutex
	check := func(digest string) error {
		c, d := net.Pipe()
		defer c.Close()
		go func() { defer d.Close(); _ = s.handle(context.Background(), d, &adapter) }()
		return serviceExchange(c, key.Seed(), serviceRequest{Nonce: "health", Digest: digest}, nil, nil)
	}
	must(t, check(s.Digest))
	if check(hash(nil)) == nil {
		t.Fatal("mismatched helper reported healthy")
	}
	adapter.Lock()
	if check(s.Digest) != errBrokerBusy {
		t.Fatal("busy broker should still respond")
	}
	adapter.Unlock()
}
