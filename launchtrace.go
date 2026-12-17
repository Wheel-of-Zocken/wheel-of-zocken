package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Local desktop only. File names and server output can reveal a hidden game.
type launchProgress struct {
	Step, File  string
	Done, Total int64
	Seconds     int
}
type launchTrace struct {
	bytes     *atomic.Int64
	mu        sync.Mutex
	start     time.Time
	progress  launchProgress
	lines     []string
	dir, path string
}

func newTrace(name string) *launchTrace {
	t := &launchTrace{start: time.Now()}
	t.step(name)
	return t
}
func (t *launchTrace) step(msg string) {
	if t == nil {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	t.progress = launchProgress{Step: msg}
	t.lines = append(t.lines, time.Now().Format("15:04:05")+"  "+msg)
}
func (t *launchTrace) snapshot() *launchProgress {
	if t == nil {
		return nil
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	p := t.progress
	p.Seconds = int(time.Since(t.start).Seconds())
	return &p
}
func (t *launchTrace) serverLog(dir, path string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.dir, t.path = dir, path
}
func (t *launchTrace) details(folder bool) (string, error) {
	if t == nil {
		return "", errors.New("Kein Startprotokoll vorhanden")
	}
	t.mu.Lock()
	out, dir, path := strings.Join(t.lines, "\n"), t.dir, t.path
	t.mu.Unlock()
	if path == "" {
		return out, nil
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return "", err
	}
	defer root.Close()
	st, err := root.Stat(path)
	if err != nil || !st.Mode().IsRegular() {
		return out + "\nWarte auf " + path + " …", nil
	}
	if folder {
		return "", openDirectory(filepath.Dir(filepath.Join(dir, path)))
	}
	f, err := root.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	const limit = 32 << 10
	data, err := io.ReadAll(io.NewSectionReader(f, max(0, st.Size()-limit), limit))
	return out + "\n\n" + path + " · letzte 32 KiB\n" + string(data), err
}
func (a *App) launchLog(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Kind   string
		Folder bool
	}
	if err := readBody(w, r, &in); err != nil {
		respond(w, nil, err)
		return
	}
	var trace *launchTrace
	if in.Kind == "match" {
		a.mu.Lock()
		h := a.host
		a.mu.Unlock()
		if h != nil {
			h.mu.Lock()
			trace = h.matchTrace
			h.mu.Unlock()
		}
	} else {
		a.free.mu.Lock()
		switch in.Kind {
		case "server":
			trace = a.free.serverTrace
		case "client":
			trace = a.free.clientTrace
		}
		a.free.mu.Unlock()
	}
	text, err := trace.details(in.Folder)
	respond(w, text, err)
}

type unpackProgress struct {
	ctx         context.Context
	trace       *launchTrace
	done, total int64
}

func (p *unpackProgress) advance(n int64, file string) error {
	if err := p.ctx.Err(); err != nil {
		return err
	}
	p.done += n
	if t := p.trace; t != nil {
		t.mu.Lock()
		if t.bytes != nil {
			t.bytes.Add(n)
		}
		t.progress.Done, t.progress.Total = p.done, p.total
		if file != "" {
			t.progress.File = file
		}
		t.mu.Unlock()
	}
	return nil
}
func (p *unpackProgress) Write(b []byte) (int, error) {
	if err := p.advance(int64(len(b)), ""); err != nil {
		return 0, err
	}
	return len(b), nil
}
func (t *launchTrace) finish(err error, ctx context.Context) {
	switch {
	case ctx.Err() != nil:
		t.step("Beendet")
	case err != nil:
		t.step(fmt.Sprintf("Fehler · %v", err))
	default:
		t.step("Prozess beendet")
	}
}
