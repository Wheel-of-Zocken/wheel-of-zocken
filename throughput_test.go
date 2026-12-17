package main

import (
	"crypto/rand"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Run with -benchtime=1x. Include discovery of the initial index, TLS and
// persistence on the receiver. Keep public discovery and relays disabled.
func BenchmarkDistribution(b *testing.B) {
	const size = 256 << 20
	b.SetBytes(size)
	for i := 0; i < b.N; i++ {
		b.StopTimer()
		src, dst := b.TempDir(), b.TempDir()
		sender, err := openPreshare(src)
		if err != nil {
			b.Fatal(err)
		}
		receiver, err := openPreshare(dst)
		if err != nil {
			b.Fatal(err)
		}
		for _, p := range []*preshare{sender, receiver} {
			cleanupTestSync(b, p)
			if err := p.identity(); err != nil {
				b.Fatal(err)
			}
			loopbackTransport(p)
		}
		share := internetShare{ID: hash([]byte("bench")), Bytes: size, Mode: "sendonly"}
		dir := sender.folder(share)
		if err := os.MkdirAll(dir, 0700); err != nil {
			b.Fatal(err)
		}
		ids := benchBlocks(b, dir, size)
		connect := func(p, remote *preshare) {
			if err := p.setLAN(share, []lanMember{{remote.id, fmt.Sprintf("tcp://127.0.0.1:%d", remote.engine.port)}}); err != nil {
				b.Fatal(err)
			}
		}
		b.StartTimer()
		start := time.Now()
		connect(sender, receiver)
		share.Mode = "receiveonly"
		connect(receiver, sender)
		first := time.Time{}
		for {
			files, err := os.ReadDir(receiver.folder(share))
			if err != nil {
				b.Fatal(err)
			}
			count := 0
			for _, f := range files {
				if validID(f.Name()) {
					count++
				}
			}
			if count > 0 && first.IsZero() {
				first = time.Now()
				b.ReportMetric(float64(first.Sub(start).Milliseconds()), "ms/first")
			}
			if count == len(ids) {
				break
			}
			if time.Since(start) > time.Minute {
				b.Fatal("timed out", count)
			}
			time.Sleep(10 * time.Millisecond)
		}
		b.StopTimer()
		sender.stopLocked()
		receiver.stopLocked()
	}
}

func benchBlocks(b *testing.B, dir string, size int) []string {
	var ids []string
	data := make([]byte, chunkSize)
	for n := 0; n < size; n += len(data) {
		rand.Read(data)
		id := hash(data)
		if err := os.WriteFile(filepath.Join(dir, id), data, 0600); err != nil {
			b.Fatal(err)
		}
		ids = append(ids, id)
	}
	return ids
}

func BenchmarkSeedCache(b *testing.B) {
	const size = 256 << 20
	c := Client{cache: b.TempDir()}
	if err := os.MkdirAll(c.blocksDir(), 0700); err != nil {
		b.Fatal(err)
	}
	pkg := Package{Chunks: benchBlocks(b, c.blocksDir(), size)}
	game := Card{Packages: map[string]Package{"local": pkg}}
	b.SetBytes(size)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := c.seedLocalBlocks(b.TempDir(), []Card{game}); err != nil {
			b.Fatal(err)
		}
	}
}

func TestSeedLocalBlocksSharedAndCorrupt(t *testing.T) {
	c := Client{cache: t.TempDir()}
	if err := os.MkdirAll(c.blocksDir(), 0700); err != nil {
		t.Fatal(err)
	}
	var ids []string
	for i := range 12 {
		data := []byte{byte(i)}
		id := hash(data)
		if i == 0 {
			data = []byte("invalid")
		}
		if err := os.WriteFile(filepath.Join(c.blocksDir(), id), data, 0600); err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}
	pkg := Package{Chunks: ids}
	g := Card{Packages: map[string]Package{"local": {Shared: &pkg}}, Mods: &pkg}
	dst := t.TempDir()
	if err := c.seedLocalBlocks(dst, []Card{g, g}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dst, ids[0])); !os.IsNotExist(err) {
		t.Fatal("corrupt block published")
	}
	for _, id := range ids[1:] {
		if data, err := os.ReadFile(filepath.Join(dst, id)); err != nil || hash(data) != id {
			t.Fatal("missing or corrupt block", id, err)
		}
	}
}
