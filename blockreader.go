package main

import (
	"crypto/cipher"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
)

// ZIP reads its central directory at the end before streaming file contents.
// Keep one authenticated block in memory to support both access patterns.
type blockReader struct {
	mu         sync.Mutex
	cache      string
	ids        []string
	aead       cipher.AEAD
	size       int64
	current    int
	raw, plain []byte
	checked    []bool
}

func newBlockReader(p Package, cache string) (*blockReader, error) {
	a, e := gcm(p.Key)
	if e != nil {
		return nil, e
	}
	overhead := int64(a.NonceSize() + a.Overhead())
	size := p.Bytes - int64(len(p.Chunks))*overhead
	if size <= 0 || int64(len(p.Chunks)) != (size-1)/chunkSize+1 {
		return nil, errors.New("Ungültige Paketgröße")
	}
	return &blockReader{cache: cache, ids: p.Chunks, aead: a, size: size, current: -1, raw: make([]byte, chunkSize+overhead+1), checked: make([]bool, len(p.Chunks))}, nil
}
func (r *blockReader) load(i int) error {
	if i == r.current {
		return nil
	}
	r.current = -1
	id := r.ids[i]
	if !validID(id) {
		return errors.New("Ungültiger Block")
	}
	f, e := os.Open(filepath.Join(r.cache, id))
	if e != nil {
		return e
	}
	n, e := io.ReadFull(f, r.raw)
	_ = f.Close()
	expected := min(int64(chunkSize), r.size-int64(i)*chunkSize) + int64(r.aead.NonceSize()+r.aead.Overhead())
	if e != io.ErrUnexpectedEOF || int64(n) != expected || hash(r.raw[:n]) != id {
		return fmt.Errorf("Beschädigter Block %d", i)
	}
	nonce := r.raw[:r.aead.NonceSize()]
	encrypted := r.raw[len(nonce):n]
	plain, e := r.aead.Open(encrypted[:0], nonce, encrypted, nil)
	if e != nil {
		return e
	}
	r.current = i
	r.plain = plain
	r.checked[i] = true
	return nil
}
func (r *blockReader) ReadAt(p []byte, off int64) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if off < 0 {
		return 0, errors.New("Ungültiger Offset")
	}
	n := 0
	for n < len(p) {
		if off >= r.size {
			return n, io.EOF
		}
		if e := r.load(int(off / chunkSize)); e != nil {
			return n, e
		}
		k := copy(p[n:], r.plain[off%chunkSize:])
		n += k
		off += int64(k)
	}
	return n, nil
}
