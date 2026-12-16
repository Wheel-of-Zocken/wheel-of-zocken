package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"time"
)

const maxArtwork = 2 << 20

func artworkType(data []byte) string {
	mime := http.DetectContentType(data)
	switch mime {
	case "image/png", "image/jpeg", "image/webp":
		return mime
	}
	// Only the two bundled demo covers may be SVG.
	for _, name := range []string{"demo/code/cover.svg", "demo/signal/cover.svg"} {
		if demo, e := assets.ReadFile(name); e == nil && bytes.Equal(demo, data) {
			return "image/svg+xml"
		}
	}
	return ""
}
func (c *Client) artFile(id, kind string) string { return filepath.Join(c.cache, "art", id+"."+kind) }
func (c *Client) artURL(id, kind string) string {
	if _, err := os.Stat(c.artFile(id, kind)); err != nil {
		return ""
	}
	return "/library/art/" + id + "/" + kind
}
func storeArtwork(path string, r io.Reader) error {
	data, err := io.ReadAll(io.LimitReader(r, maxArtwork+1))
	if err != nil {
		return err
	}
	if len(data) > maxArtwork || artworkType(data) == "" {
		return errors.New("Bitte PNG, JPEG oder WebP bis 2 MiB wählen")
	}
	return atomicFile(path, func(f *os.File) error { _, err := f.Write(data); return err })
}
func (c *Client) cacheArtwork(event, id string, g Card) {
	l := c.connection()
	if g.Name == "" || l.Event != event || l.Host == "" || !aliasPattern.MatchString(g.Alias) {
		return
	}
	for kind, ref := range map[string]string{"cover": g.Cover, "poster": g.Poster} {
		if ref == "" || c.artURL(id, kind) != "" {
			continue
		}
		// Ignore absolute URLs or third-party image hosts supplied by a controller.
		path := "/" + kind + "s/" + url.PathEscape(event) + "/" + g.Alias
		if path != ref {
			continue
		}
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, l.Host+path, nil)
		if err == nil {
			if res, e := httpc.Do(req); e == nil {
				if res.StatusCode == http.StatusOK {
					_ = storeArtwork(c.artFile(id, kind), res.Body)
				}
				res.Body.Close()
			}
		}
		cancel()
	}
}
func (c *Client) serveArt(w http.ResponseWriter, r *http.Request) {
	id, kind := r.PathValue("id"), r.PathValue("kind")
	if !validID(id) || (kind != "cover" && kind != "poster" && kind != "custom") {
		http.NotFound(w, r)
		return
	}
	data, err := os.ReadFile(c.artFile(id, kind))
	mime := artworkType(data)
	if err != nil || mime == "" {
		http.NotFound(w, r)
		return
	}
	serveArtwork(w, data)
}
func serveArtwork(w http.ResponseWriter, data []byte) {
	w.Header().Set("Content-Type", artworkType(data))
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; sandbox")
	_, _ = w.Write(data)
}
func (c *Client) uploadArt(w http.ResponseWriter, r *http.Request) {
	c.disk.Lock()
	defer c.disk.Unlock()
	id := r.PathValue("id")
	if _, ok := c.library.Items[id]; !validID(id) || !ok {
		http.NotFound(w, r)
		return
	}
	respond(w, true, storeArtwork(c.artFile(id, "custom"), r.Body))
}
