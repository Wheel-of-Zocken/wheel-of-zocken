package main

import (
	"errors"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"
)

func start(cmd *exec.Cmd) error {
	if e := cmd.Start(); e != nil {
		return e
	}
	go func() { _ = cmd.Wait() }()
	return nil
}
func browser(address string) error {
	switch runtime.GOOS {
	case "windows":
		return start(exec.Command("rundll32", "url.dll,FileProtocolHandler", address))
	case "darwin":
		return start(exec.Command("open", address))
	default:
		return start(exec.Command("xdg-open", address))
	}
}
func guard(handler http.Handler, addr string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != addr || (r.Method != "GET" && (r.Header.Get("Origin") != "http://"+addr || r.Header.Get("X-WOZ") != "1")) {
			http.Error(w, "Lokaler Zugriff erforderlich", 403)
			return
		}
		handler.ServeHTTP(w, r)
	})
}
func (c *Client) launch(alias string) error {
	c.disk.Lock()
	defer c.disk.Unlock()
	l := c.connection()
	var v View
	if e := call("GET", l.Host+"/event?platform="+runtime.GOOS, l.Credential, nil, &v); e != nil {
		return e
	}
	if v.ID != l.Event {
		return errors.New("Event hat gewechselt")
	}
	for _, g := range v.Games {
		if g.Alias != alias {
			continue
		}
		p, ok := g.Packages["local"]
		if !ok || p.Entry == "" {
			break
		}
		if v.PropServer && alias == v.Selected && p.Entry == "cstrike_win64.exe" {
			u, err := url.Parse(l.Host)
			if err != nil || u.Hostname() == "" {
				return errors.New("Controller-Adresse fehlt")
			}
			host := u.Hostname()
			// A local CS:S client needs the adapter address of its dedicated server.
			if net.ParseIP(host).IsLoopback() || strings.EqualFold(host, "localhost") {
				host = lanAddress()
			}
			return c.startGame(l, v.ID, alias, p, "+connect", net.JoinHostPort(host, "27015"))
		}
		return c.startGame(l, v.ID, alias, p)
	}
	return errors.New("Spiel ist noch versiegelt")
}
func (c *Client) startGame(l Link, event, alias string, p Package, extra ...string) error {
	if !fs.ValidPath(p.Entry) || !filepath.IsLocal(filepath.FromSlash(p.Entry)) || strings.Contains(p.Entry, "\\") {
		return errors.New("Ungültige Startdatei")
	}
	dir := c.dir(View{ID: event}, p)
	id := filepath.Base(dir)
	command := c.library.Items[id].Command
	if c.running[id] {
		return errors.New("Spiel läuft bereits")
	}
	file := filepath.Join(dir, filepath.FromSlash(p.Entry))
	if _, e := os.Stat(file); e != nil {
		return errors.New("Installation läuft noch")
	}
	if p.Runner == "web" {
		err := c.launchWeb(l, dir, p.Entry, alias)
		if err == nil {
			c.trackPlay(id, now(), 0)
		}
		return err
	}
	cmd, err := gameCommand(dir, file, p, command, extra...)
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	if c.running == nil {
		c.running = map[string]bool{}
	}
	c.running[id] = true
	started := time.Now()
	c.trackPlay(id, started.UnixMilli(), 0)
	go func() {
		_ = cmd.Wait()
		elapsed := time.Since(started).Milliseconds()
		c.disk.Lock()
		defer c.disk.Unlock()
		delete(c.running, id)
		c.trackPlay(id, started.UnixMilli(), elapsed)
	}()
	return nil
}
func (c *Client) launchWeb(l Link, dir, entry, alias string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if u := c.gameURLs[dir]; u != "" {
		return browser(u)
	}
	ln, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		return e
	}
	mux := http.NewServeMux()
	mux.Handle("/", http.FileServer(http.Dir(dir)))
	mux.HandleFunc("/arcade", func(w http.ResponseWriter, r *http.Request) {
		var a Guess
		if r.Method == "POST" {
			if e := readBody(w, r, &a); e != nil {
				respond(w, nil, e)
				return
			}
		}
		var out Arena
		var in any
		if r.Method == "POST" {
			in = a
		}
		err := call(r.Method, l.Host+"/arcade?alias="+alias, l.Credential, in, &out)
		respond(w, out, err)
	})
	go http.Serve(ln, guard(mux, ln.Addr().String()))
	address := "http://" + ln.Addr().String() + "/" + entry
	c.gameURLs[dir] = address
	return browser(address)
}

type Arena struct {
	Turn, Target, Step int
	Until, Now         int64
	Score              map[int]int
	Phase, Alias       string
}
type Guess struct{ Turn, Value int }

func (a *Arena) rotate() { a.Turn++; a.Target = pick(9); a.Step = 1 + pick(4) }
func (h *Host) arcadeHTTP(w http.ResponseWriter, r *http.Request) {
	h.mu.Lock()
	defer h.mu.Unlock()
	id := h.E.Credentials[strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")]
	phase := h.E.Phase
	if id == "" || r.URL.Query().Get("alias") != h.E.Selected || (phase != "brief" && phase != "practice" && phase != "paused" && phase != "ready" && phase != "match") {
		respond(w, nil, errors.New("Arena ist geschlossen"))
		return
	}
	team := 0
	for _, p := range h.E.Players {
		if p.ID == id {
			team = p.Team
		}
	}
	if team == 0 {
		respond(w, nil, errors.New("Kein Team"))
		return
	}
	a := &h.arcade
	mode := "Training"
	if phase == "match" {
		mode = "Match"
	}
	if a.Score == nil || a.Alias != h.E.Selected || a.Phase != mode {
		duration := h.E.DemoSeconds
		if duration < 1 {
			duration = 60
		}
		start := now()
		if mode == "Match" && h.E.MatchStart > 0 {
			start = h.E.MatchStart
		}
		*a = Arena{Turn: a.Turn, Score: map[int]int{}, Phase: mode, Alias: h.E.Selected, Until: start + int64(duration)*1000}
		for team := 1; team <= h.current().Teams; team++ {
			a.Score[team] = 0
		}
		a.rotate()
	}
	if r.Method == "POST" && now() < a.Until {
		var guess Guess
		if e := readBody(w, r, &guess); e != nil {
			respond(w, nil, e)
			return
		}
		answer := a.Target
		if h.current().Name == "Codeknacker" {
			answer = a.Target + 3*a.Step
		}
		if guess.Turn == a.Turn && guess.Value == answer {
			a.Score[team]++
			a.rotate()
		}
	}
	a.Now = now()
	respond(w, *a, nil)
}
func lanAddress() string {
	ips, _ := net.InterfaceAddrs()
	for _, addr := range ips {
		if ip, ok := addr.(*net.IPNet); ok && !ip.IP.IsLoopback() && ip.IP.To4() != nil {
			return ip.IP.String()
		}
	}
	return "127.0.0.1"
}

func gameCommand(dir, file string, p Package, command string, extra ...string) (*exec.Cmd, error) {
	cmd := exec.Command(file)
	cmd.Dir = filepath.Dir(file)
	if p.Runtime != nil && (command == "" || strings.Contains(command, "%command%")) {
		var err error
		cmd, err = bundledCommand(dir, file, p.Runner)
		if err != nil {
			return nil, err
		}
	} else if p.Runner == "proton" && (command == "" || strings.Contains(command, "%command%")) {
		if runtime.GOOS != "linux" {
			return nil, errors.New("Proton benötigt Linux")
		}
		home, _ := os.UserHomeDir()
		steam := os.Getenv("STEAM_COMPAT_CLIENT_INSTALL_PATH")
		if steam == "" {
			steam = filepath.Join(home, ".steam", "steam")
		}
		proton := os.Getenv("WOZ_PROTON")
		if proton == "" {
			matches, _ := filepath.Glob(filepath.Join(steam, "steamapps", "common", "Proton*", "proton"))
			slices.Sort(matches)
			if len(matches) > 0 {
				proton = matches[len(matches)-1]
			}
		}
		if proton == "" {
			return nil, errors.New("Proton fehlt. Steam-Proton installieren oder WOZ_PROTON setzen.")
		}
		prefix := filepath.Join(dir, ".proton")
		if e := os.MkdirAll(prefix, 0700); e != nil {
			return nil, e
		}
		cmd = exec.Command(proton, "run", file)
		// NixOS runs upstream Proton inside its Steam FHS environment.
		if _, err := os.Stat("/etc/NIXOS"); err == nil {
			wrapper, err := exec.LookPath("steam-run")
			if err != nil {
				return nil, errors.New("Proton benötigt auf NixOS steam-run im Suchpfad.")
			}
			cmd = exec.Command(wrapper, proton, "run", file)
		}
		cmd.Dir = filepath.Dir(file)
		cmd.Env = append(os.Environ(), "STEAM_COMPAT_DATA_PATH="+prefix, "STEAM_COMPAT_CLIENT_INSTALL_PATH="+steam)
	}
	if p.Entry == "cstrike_win64.exe" {
		cmd.Args = append(cmd.Args, "-novid")
	}
	cmd.Args = append(cmd.Args, extra...)
	if command != "" {
		args, err := launchArgs(command, cmd.Args)
		if err != nil {
			return nil, err
		}
		program := args[0]
		if filepath.IsLocal(program) && strings.ContainsAny(program, "/\\") {
			program = filepath.Join(dir, program)
		}
		custom := exec.Command(program, args[1:]...)
		custom.Dir, custom.Env = cmd.Dir, cmd.Env
		cmd = custom
	}
	return cmd, nil
}
