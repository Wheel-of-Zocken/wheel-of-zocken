package main

import (
	"bytes"
	"context"
	"net/netip"
	"os"
	"testing"
	"time"
)

func TestCandidate(t *testing.T) {
	i := newIntroduction(token())
	now := time.Now()
	addr := netip.MustParseAddrPort("192.0.2.1:12345")
	data, err := i.encode(addr, now)
	must(t, err)
	if bytes.Contains(data, []byte(addr.String())) {
		t.Fatal("plaintext candidate")
	}
	got, e := i.decode(data, now)
	if e != nil || got != addr {
		t.Fatal(got, e)
	}
	if _, e = i.decode(data, now.Add(4*time.Minute)); e == nil {
		t.Fatal("stale")
	}
	if _, e = newIntroduction(token()).decode(data, now); e == nil {
		t.Fatal("wrong invitation")
	}
	data[len(data)-1] ^= 1
	if _, e = i.decode(data, now); e == nil {
		t.Fatal("tampered")
	}
}
func TestDirectoryRoundtrip(t *testing.T) {
	if os.Getenv("ZOCKRAD_TEST_DIRECTORY") == "" {
		t.Skip("live directory disabled")
	}
	i := newIntroduction(token())
	addr := netip.MustParseAddrPort("192.0.2.1:12345")
	data, err := i.encode(addr, time.Now())
	must(t, err)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	for _, base := range directories {
		if _, err = i.exchange(ctx, base, data); err != nil {
			t.Log(base, err)
			continue
		}
		got, err := i.exchange(ctx, base, nil)
		if err == nil && got == addr {
			return
		}
		t.Log(base, err)
	}
	t.Fatal("no directory succeeded")
}
