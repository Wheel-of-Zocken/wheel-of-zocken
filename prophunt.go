package main

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"
)

// These fixed server profiles are local controller actions. No player or
// network message can supply an executable path or an argument list.
type matchServer struct {
	alias, level, status string
	cancel               context.CancelFunc
	done                 chan struct{}
	ready                bool
}

func (g Game) sourceServer() bool {
	return g.Mods != nil || g.Packages[runtime.GOOS].Entry == "cstrike_win64.exe"
}
func (g Game) serverMode() string {
	if g.Mods != nil {
		return "Prop Hunt"
	}
	return "Teamwettkampf"
}

var propMaps = []string{"de_dust2", "cs_office", "cs_italy", "de_inferno", "de_nuke"}

func (h *Host) propAction(op, level string) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if op == "stop" && h.match != nil {
		h.match.status = "Server wird beendet …"
		h.match.ready = false
		h.match.cancel()
		return nil
	}
	if op != "start" || !slices.Contains(propMaps, level) {
		return errors.New("Unbekannte Serveraktion oder Karte")
	}
	g := h.current()
	if g == nil || !g.sourceServer() || !h.E.Seen[g.Alias] || h.E.Phase == "spin" {
		return errors.New("Zuerst CS:S enthüllen")
	}
	if h.match != nil {
		return errors.New("Matchserver bereits aktiv")
	}
	ctx, cancel := context.WithCancel(context.Background())
	m := &matchServer{g.Alias, level, "Serverdateien werden vorbereitet …", cancel, make(chan struct{}), false}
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
		m.cancel()
		h.match = nil
		close(m.done)
		h.mu.Unlock()
	}()
	var dir string
	dir, err = serverFiles(h.dir, h.storage, g)
	if err != nil || ctx.Err() != nil {
		return
	}
	h.mu.Lock()
	m.status = "Starte " + g.serverMode() + " · " + m.level
	h.mu.Unlock()
	err = runSource(ctx, dir, g.Packages[runtime.GOOS].Runner, m.level, "0.0.0.0", g.Mods != nil, func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		if ctx.Err() == nil {
			m.status = g.serverMode() + " läuft · " + m.level
			m.ready = true
		}
	})
}

func serverFiles(home, store string, g Game) (string, error) {
	p, ok := g.Packages[runtime.GOOS]
	if !ok || !g.sourceServer() {
		return "", errors.New("Serverpaket fehlt")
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
		return target, nil
	}
	stage, err := os.MkdirTemp(base, ".build-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(stage)
	dir := filepath.Join(stage, "server")
	p.Entry = "srcds_win64.exe"
	if err = install(p, store, dir); err != nil {
		return "", err
	}
	if g.Mods == nil {
		return target, os.Rename(dir, target)
	}
	if err = extract(*g.Mods, store, stage); err != nil {
		return "", err
	}
	for _, part := range propParts {
		path := filepath.Join(stage, ".woz-runtime", part.file)
		if err = part.verify(path); err != nil {
			return "", err
		}
		if err = installPlugin(path, filepath.Join(dir, "cstrike")); err != nil {
			return "", err
		}
	}
	config := filepath.Join(dir, "cstrike/addons/sourcemod/configs/core.cfg")
	data, err := os.ReadFile(config)
	if err != nil {
		return "", err
	}
	// Use only the package's tested plugin data. Avoid online updater traffic.
	lines := strings.Split(string(data), "\n")
	for i, line := range lines {
		if strings.HasPrefix(strings.TrimSpace(line), `"DisableAutoUpdate"`) {
			lines[i] = ` "DisableAutoUpdate" "yes"`
		}
	}
	if err = os.WriteFile(config, []byte(strings.Join(lines, "\n")), 0600); err != nil {
		return "", err
	}
	return target, os.Rename(dir, target)
}

func installPlugin(path, dir string) error {
	z, err := zip.OpenReader(path)
	if err != nil {
		return err
	}
	defer z.Close()
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	for _, f := range z.File {
		name := strings.TrimPrefix(f.Name, "css_hide_and_seek_1.6.0/upload to server/")
		if f.FileInfo().IsDir() || !(strings.HasPrefix(name, "addons/") || strings.HasPrefix(name, "cfg/") || strings.HasPrefix(name, "sound/")) {
			continue
		}
		if !f.Mode().IsRegular() || !filepath.IsLocal(name) || strings.Contains(name, "\\") {
			return errors.New("Ungültiger Pluginpfad")
		}
		if err = root.MkdirAll(filepath.Dir(name), 0700); err != nil {
			return err
		}
		in, err := f.Open()
		if err != nil {
			return err
		}
		out, err := root.OpenFile(name, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600)
		if err != nil {
			in.Close()
			return err
		}
		_, err = io.Copy(out, in)
		in.Close()
		ce := out.Close()
		if err != nil {
			return err
		}
		if ce != nil {
			return ce
		}
	}
	return nil
}

func runSource(ctx context.Context, dir, runner, level, bind string, prop bool, ready func()) error {
	test, err := net.ListenPacket("udp4", net.JoinHostPort(bind, "27015"))
	if err != nil {
		return errors.New("UDP-Port 27015 ist belegt")
	}
	test.Close()
	exe := filepath.Join(dir, "srcds_win64.exe")
	cmd := exec.Command(exe)
	cmd.Dir = dir
	if runner != "native" {
		cmd, err = bundledCommand(dir, exe, runner)
		if err != nil {
			return err
		}
	}
	cmd.Args = append(cmd.Args, "-game", "cstrike", "-console", "-condebug", "-conclearlog", "-ip", bind, "-port", "27015", "+sv_lan", "1", "+log", "on", "+hostname", "Wheel of Zocken", "+map", level)
	log := filepath.Join(dir, "cstrike", "console.log")
	if err = os.Remove(log); err != nil && !os.IsNotExist(err) {
		return err
	}
	configureServer(cmd)
	if err = cmd.Start(); err != nil {
		return err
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
			return fmt.Errorf("Server beendet (%v) · %s", err, log)
		case <-limit.C:
			killServer(cmd)
			<-ended
			return fmt.Errorf("CS:S nicht bereit · %s", log)
		case <-tick.C:
			f, err := os.Open(log)
			if err != nil {
				continue
			}
			data, _ := io.ReadAll(io.LimitReader(f, 2<<20))
			f.Close()
			if (!prop || bytes.Contains(data, []byte("Hide and Seek >> Loading whistle"))) && bytes.Contains(data, []byte("ports 27015 SV")) && bytes.Contains(data, []byte("Started map \""+level+"\"")) {
				tick.Stop()
				limit.Stop()
				ready()
			}
		}
	}
}

func (a *App) propHandler(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	h := a.host
	a.mu.Unlock()
	if h == nil {
		http.NotFound(w, r)
		return
	}
	var in struct{ Op, Map string }
	err := readBody(w, r, &in)
	if err == nil {
		err = h.propAction(in.Op, in.Map)
	}
	respond(w, true, err)
}
