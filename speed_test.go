package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"testing/fstest"
)

// 64 MiB of already-compressed-like assets, warm source, empty destination.
// Run with -benchtime=3x; fetching includes verification and durable writes.
func BenchmarkGameDelivery(b *testing.B) {
	src := fstest.MapFS{}
	for i := range 32 {
		src[fmt.Sprintf("asset-%02d", i)] = &fstest.MapFile{Data: randomBytes(2 << 20)}
	}
	store := b.TempDir()
	p, err := pack(src, "asset-00", store)
	if err != nil {
		b.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /blocks/{id}", serveBlocks(store))
	server := httptest.NewServer(mux)
	defer server.Close()
	b.Run("Fetch", func(b *testing.B) {
		b.SetBytes(64 << 20)
		for i := 0; i < b.N; i++ {
			c := Client{cache: b.TempDir(), verified: map[string]bool{}}
			var wg sync.WaitGroup
			for worker := range 4 {
				wg.Add(1)
				go func() {
					defer wg.Done()
					for j := worker; j < len(p.Chunks); j += 4 {
						if err := c.fetch(p.Chunks[j], []string{server.URL}); err != nil {
							b.Error(err)
							return
						}
					}
				}()
			}
			wg.Wait()
		}
	})
	b.Run("Install", func(b *testing.B) {
		base := b.TempDir()
		b.SetBytes(64 << 20)
		for i := 0; i < b.N; i++ {
			target := filepath.Join(base, fmt.Sprint(i))
			if err := install(p, store, target); err != nil {
				b.Fatal(err)
			}
			b.StopTimer()
			os.RemoveAll(target)
			b.StartTimer()
		}
	})
}
