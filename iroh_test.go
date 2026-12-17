package main

import (
	"bytes"
	"context"
	"os"
	"testing"
	"time"
)

func TestCommunityHandshake(t *testing.T) {
	if os.Getenv("ZOCKRAD_TEST_RELAY") == "" {
		t.Skip("live test")
	}
	key := token()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	a, e := dialRelay(ctx, community[0], key, "guest", "host")
	must(t, e)
	defer a.Close()
	b, e := dialRelay(ctx, community[0], key, "host", "guest")
	must(t, e)
	defer b.Close()
	msg := randomBytes(64)
	must(t, a.send(msg))
	got, e := b.receive()
	must(t, e)
	if !bytes.Equal(got, msg) {
		t.Fatal("data mismatch")
	}
}
