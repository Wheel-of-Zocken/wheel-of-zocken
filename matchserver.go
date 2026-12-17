package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"time"
)

// Only the local controller can choose a predefined server option.
type matchServer struct {
	alias, choice, status, address string
	cancel                         context.CancelFunc
	done                           chan struct{}
	ready                          bool
}

func (h *Host) matchAction(op, choice string) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if op == "stop" && h.match != nil {
		h.match.status = "Server wird beendet …"
		h.match.ready = false
		h.match.cancel()
		return nil
	}
	if op != "start" {
		return errors.New("Unbekannte Serveraktion")
	}
	g := h.current()
	if g == nil || !g.localPackage().server().allows(choice) || !h.E.Seen[g.Alias] || h.E.Phase == "spin" {
		return errors.New("Spiel zuerst enthüllen und gültige Serveroption wählen")
	}
	if h.match != nil {
		return errors.New("Matchserver bereits aktiv")
	}
	ctx, cancel := context.WithCancel(context.Background())
	m := &matchServer{alias: g.Alias, choice: choice, status: "Serverdateien werden vorbereitet …", cancel: cancel, done: make(chan struct{}), address: g.localPackage().server().address()}
	h.matchTrace = newTrace("Matchserver · " + g.Name)
	h.match = m
	h.matchError = ""
	go h.runMatch(ctx, m, *g)
	return nil
}
func (h *Host) stopMatch() {
	h.mu.Lock()
	m := h.match
	h.mu.Unlock()
	if m != nil {
		m.cancel()
		<-m.done
	}
}

func (h *Host) runMatch(ctx context.Context, m *matchServer, g Game) {
	var err error
	defer func() {
		h.mu.Lock()
		if err != nil && ctx.Err() == nil {
			h.matchError = err.Error()
		}
		h.matchTrace.finish(err, ctx)
		m.cancel()
		h.match = nil
		close(m.done)
		h.mu.Unlock()
	}()
	var dir string
	dir, err = serverFiles(ctx, h.matchTrace, h.dir, h.storage, g)
	if err != nil || ctx.Err() != nil {
		return
	}
	h.mu.Lock()
	m.status = "Starte " + g.Name + " · " + m.choice
	h.mu.Unlock()
	err = runServer(ctx, h.matchTrace, dir, g.localPackage(), m.choice, func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		if ctx.Err() == nil {
			m.status = g.Name + " läuft · " + m.choice
			m.ready = true
		}
	})
}

func serverFiles(ctx context.Context, trace *launchTrace, home, store string, g Game) (string, error) {
	p := g.localPackage()
	if err := p.server().validate(); err != nil {
		return "", err
	}
	parts := []Package{p}
	if g.Mods != nil {
		parts = append(parts, *g.Mods)
	}
	b, _ := json.Marshal(parts)
	base, err := filepath.Abs(filepath.Join(home, "servers"))
	if err != nil {
		return "", err
	}
	if err = os.MkdirAll(base, 0700); err != nil {
		return "", err
	}
	target := filepath.Join(base, hash(b))
	if s, e := os.Stat(target); e == nil && s.IsDir() {
		trace.step("Vorhandene Serverdateien verwenden")
		return target, nil
	}
	p.Entry = p.server().Entry
	return target, installWithExtra(ctx, trace, p, store, target, g.Mods)
}

func runServer(ctx context.Context, trace *launchTrace, dir string, p Package, choice string, ready func()) error {
	s := p.server()
	if !s.allows(choice) {
		return errors.New("Ungültiges Serverprofil oder ungültige Auswahl")
	}
	var probe io.Closer
	var err error
	if s.Protocol == "tcp" {
		probe, err = net.Listen("tcp4", ":"+s.port())
	} else {
		probe, err = net.ListenPacket("udp4", ":"+s.port())
	}
	if err != nil {
		return fmt.Errorf("Port %d ist belegt", s.Port)
	}
	probe.Close()
	p.Entry = s.Entry
	p.Profile = &LaunchProfile{Environment: p.Profile.Environment}
	args := expandArgs(s.Args, lanAddress(), s.port(), choice)
	trace.step("Starte " + s.Entry + " · " + choice)
	cmd, err := gameCommand(dir, filepath.Join(dir, filepath.FromSlash(s.Entry)), p, "", args...)
	if err != nil {
		return err
	}
	markers := expandArgs(s.ReadyContains, lanAddress(), s.port(), choice)
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	var previous os.FileInfo
	var tail []byte
	if s.ReadyLog != "" {
		previous, _ = root.Stat(s.ReadyLog)
		// Distinguish an appended log from one truncated at startup.
		if previous != nil && previous.Mode().IsRegular() {
			if f, e := root.Open(s.ReadyLog); e == nil {
				tail = make([]byte, min(previous.Size(), 4096))
				if _, e = f.ReadAt(tail, previous.Size()-int64(len(tail))); e != nil {
					tail = nil
				}
				f.Close()
			}
		}
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	configureServer(cmd)
	if err = cmd.Start(); err != nil {
		return err
	}
	if s.ReadyLog != "" {
		trace.serverLog(dir, s.ReadyLog)
		trace.step("Warte auf Bereitschaft · " + s.ReadyLog)
	}
	ended := make(chan error, 1)
	go func() { ended <- cmd.Wait() }()
	tick := time.NewTicker(500 * time.Millisecond)
	defer tick.Stop()
	limit := time.NewTimer(120 * time.Second)
	defer limit.Stop()
	for {
		select {
		case <-ctx.Done():
			killServer(cmd)
			<-ended
			return nil
		case err := <-ended:
			return fmt.Errorf("Server beendet (%v)", err)
		case <-limit.C:
			killServer(cmd)
			<-ended
			return fmt.Errorf("Server nicht bereit · %s", s.ReadyLog)
		case <-tick.C:
			if s.ReadyLog == "" {
				tick.Stop()
				limit.Stop()
				trace.step("Server bereit · " + s.address())
				ready()
				continue
			}
			f, err := root.Open(s.ReadyLog)
			if err != nil {
				continue
			}
			st, err := f.Stat()
			if err != nil || !st.Mode().IsRegular() || previous != nil && os.SameFile(previous, st) && st.ModTime() == previous.ModTime() && st.Size() == previous.Size() {
				f.Close()
				continue
			}
			var start int64
			if len(tail) > 0 && os.SameFile(previous, st) && st.Size() > previous.Size() {
				check := make([]byte, len(tail))
				if _, e := f.ReadAt(check, previous.Size()-int64(len(check))); e == nil && bytes.Equal(check, tail) {
					start = previous.Size()
				}
			}
			data, err := io.ReadAll(io.NewSectionReader(f, start, 2<<20))
			f.Close()
			if err == nil && !slices.ContainsFunc(markers, func(marker string) bool { return !bytes.Contains(data, []byte(marker)) }) {
				tick.Stop()
				limit.Stop()
				trace.step("Server bereit · " + s.address())
				ready()
			}
		}
	}
}

func (a *App) matchHandler(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	h := a.host
	a.mu.Unlock()
	if h == nil {
		http.NotFound(w, r)
		return
	}
	var in struct{ Op, Choice string }
	err := readBody(w, r, &in)
	if err == nil {
		err = h.matchAction(in.Op, in.Choice)
	}
	respond(w, true, err)
}
