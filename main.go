package main

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"

	"github.com/syncthing/syncthing/lib/locations"
)

//go:embed ui
var assets embed.FS
var uiFiles, _ = fs.Sub(assets, "ui")
var static = http.StripPrefix("/ui/", http.FileServer(http.FS(uiFiles))).ServeHTTP

func page(w http.ResponseWriter, r *http.Request) {
	b, _ := assets.ReadFile("ui/index.html")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(b)
}

type App struct {
	relayOff            atomic.Bool
	remote              map[string]*eventSession
	eventKey, eventName string
	planning            bool
	live                *publication
	staging             string
	free                freeSession
	overlay             overlay
	desktop             context.Context
	projector           projector
	internet            *preshare

	mu           sync.Mutex
	host         *Host
	stop         func()
	client       *Client
	dir, storage string
}

func (a *App) local() http.Handler {
	mux := http.NewServeMux()
	a.desktopRoutes(mux)
	mux.HandleFunc("POST /invite-event", a.inviteEvent)
	mux.HandleFunc("POST /relay-policy", a.relayPolicy)
	mux.HandleFunc("GET /covers/{event}/{alias}", a.remoteCover)
	mux.HandleFunc("POST /events", a.eventsHandler)
	if a.client != nil {
		a.preferenceRoutes(mux)
	}
	a.updateRoutes(mux)
	a.partyLocal(mux)
	mux.HandleFunc("POST /drop", a.dropFile)
	a.catalogRoutes(mux)
	mux.HandleFunc("POST /distribution", a.nodeHandler)
	mux.HandleFunc("POST /matchserver", a.matchHandler)
	mux.HandleFunc("POST /freeplay", a.freeHandler)
	mux.HandleFunc("POST /launchlog", a.launchLog)
	mux.HandleFunc("POST /overlay", a.overlayHandler)
	mux.HandleFunc("POST /library", a.client.handleLibrary)
	mux.HandleFunc("POST /library/art/{id}", a.client.uploadArt)
	mux.HandleFunc("GET /library/art/{id}/{kind}", a.client.serveArt)
	mux.HandleFunc("POST /preshare", func(w http.ResponseWriter, r *http.Request) { a.internet.handle(a, w, r) })
	mux.HandleFunc("POST /quit", func(w http.ResponseWriter, r *http.Request) { respond(w, true, nil); go a.stop() })
	mux.HandleFunc("GET /{$}", page)
	mux.HandleFunc("GET /ui/", static)
	mux.HandleFunc("GET /find", func(w http.ResponseWriter, r *http.Request) { respond(w, discover(), nil) })
	mux.HandleFunc("POST /host", func(w http.ResponseWriter, r *http.Request) {
		a.mu.Lock()
		defer a.mu.Unlock()
		respond(w, true, a.hostEvent())
	})
	mux.HandleFunc("POST /join", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Host, Name string }
		if e := readBody(w, r, &in); e != nil {
			respond(w, nil, e)
			return
		}
		code := strings.TrimSpace(in.Host)
		var host string
		var e error
		if strings.HasPrefix(code, eventPrefix) {
			host, e = internetEvents.connect(r.Context(), code)
		} else {
			host, e = normalizeHost(code)
		}
		a.mu.Lock()
		defer a.mu.Unlock()
		if e != nil {
			respond(w, nil, e)
			return
		}
		var v View
		e = call("GET", host+"/event", "", nil, &v)
		if e != nil {
			respond(w, nil, e)
			return
		}
		old := a.client.connection()
		if old.Event == v.ID && old.ID != "" && old.Host != host && isRemote(host) && old.matches(host) {
			old.Host = host
		}
		if old.Event != v.ID || old.Host != host {
			if old.ID != "" {
				if e = saveJSON(a.client.eventLinkFile(old.Host, old.Event), old); e != nil {
					respond(w, nil, e)
					return
				}
			}
			old = a.client.savedLink(host, v.ID)
		}
		l := Link{Host: host, Name: in.Name, Credential: token(), Event: v.ID}
		if old.Event == v.ID && old.ID != "" {
			l.Credential = old.Credential
			l.LANSecret = old.LANSecret
		}
		pub, e := l.publicKey()
		if e != nil {
			respond(w, nil, e)
			return
		}
		e = call("POST", host+"/join", "", map[string]any{"Name": in.Name, "Credential": l.Credential, "LANKey": pub}, &l.ID)
		if e == nil {
			e = saveJSON(filepath.Join(a.client.cache, "identity.json"), l)
		}
		if e == nil {
			a.client.mu.Lock()
			a.client.link = l
			if !isRemote(host) {
				internetEvents.disconnect()
			}
			a.client.status = map[string]Status{}
			a.client.mu.Unlock()
		}
		respond(w, true, e)
	})
	mux.HandleFunc("GET /local", func(w http.ResponseWriter, r *http.Request) {
		a.mu.Lock()
		h := a.host
		planning, title := a.planning, a.eventName
		a.mu.Unlock()
		c := a.client
		l := c.connection()
		type local struct {
			Planning                     bool
			EventName                    string
			Tray                         string
			Free                         freeView
			Desk                         *Desk
			Hardware                     *Hardware
			Compatibility                map[string]Compatibility
			Route                        *linkRoute
			RelaysOff                    bool
			Online                       bool
			Host, LANOffered             bool
			LAN, Player, Platform, Error string
			View                         *View
			Status                       map[string]Status
		}
		out := local{RelaysOff: a.relayOff.Load(), Planning: planning, EventName: title, Tray: takeTray(), Free: a.free.view(), Hardware: c.hardware.Load(), Compatibility: map[string]Compatibility{}, Host: h != nil, Platform: runtime.GOOS}
		if h != nil {
			out.LAN = lanAddress() + ":" + port
			h.mu.Lock()
			e := h.advance()
			desk := h.desk()
			out.Desk = &desk
			if out.Hardware != nil {
				for _, g := range h.catalog {
					out.Compatibility[g.Alias] = assess(g.requirementsCard(runtime.GOOS), *out.Hardware)
				}
			}
			v := h.view(runtime.GOOS, false)
			v.Connections = h.lobbyConnections(v)
			h.mu.Unlock()
			if e != nil {
				respond(w, nil, e)
				return
			}
			out.View = &v
		}
		if !planning && l.ID != "" && (h == nil || out.View.ID == l.Event) {
			var v View
			e := call("GET", l.Host+"/event?platform="+runtime.GOOS+"&lobby=1&lan="+l.ID, l.Credential, nil, &v)
			if e != nil {
				out.Error = "Verbindung unterbrochen · " + e.Error()
			} else if v.ID != l.Event {
				out.Error = "Neues Event · bitte erneut beitreten"
			} else {
				out.Player = l.ID
				out.Online = isRemote(l.Host)
				if out.Online {
					out.Route = internetEvents.route()
				}
				out.LANOffered = len(v.LANOffer) > 0
				v.LANOffer = nil
				out.View = &v
				c.mu.RLock()
				out.Status = map[string]Status{}
				for k, s := range c.status {
					out.Status[k] = s
				}
				c.mu.RUnlock()
			}
		}
		if out.View != nil {
			base := l.Host
			if isRemote(base) {
				base = ""
			}
			if out.Host {
				base = "http://127.0.0.1:" + port
			}
			for i := range out.View.Games {
				g := &out.View.Games[i]
				if out.Hardware != nil {
					out.Compatibility[g.Alias] = assess(*g, *out.Hardware)
				}
				if g.Cover != "" {
					if planning {
						g.Cover = "/catalog/art/" + g.Alias + "/cover"
					} else {
						g.Cover = base + g.Cover
					}
				}
			}
		}
		respond(w, out, nil)
	})
	mux.HandleFunc("POST /collection", func(w http.ResponseWriter, r *http.Request) {
		a.mu.Lock()
		h := a.host
		a.mu.Unlock()
		if h == nil {
			respond(w, nil, errors.New("Controller erforderlich"))
			return
		}
		var in collectionRequest
		e := readBody(w, r, &in)
		if e == nil {
			e = h.prepare(in)
		}
		respond(w, true, e)
	})
	mux.HandleFunc("POST /action", func(w http.ResponseWriter, r *http.Request) {
		a.mu.Lock()
		defer a.mu.Unlock()
		h := a.host
		if h == nil {
			respond(w, nil, errors.New("Controller erforderlich"))
			return
		}
		var act Action
		e := readBody(w, r, &act)
		h.mu.Lock()
		defer h.mu.Unlock()
		if e == nil {
			e = h.advance()
		}
		if e == nil && a.planning && act.Op == "spin" {
			e = errors.New("Zuerst das LAN-Event starten")
		}
		if e == nil {
			e = h.act(act)
		}
		respond(w, true, e)
	})
	mux.HandleFunc("POST /launch", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Alias string }
		e := readBody(w, r, &in)
		if e == nil {
			e = a.client.launch(in.Alias)
		}
		respond(w, true, e)
	})
	// Serialize controller changes with local operations that hold a reference
	// to the current host. In particular a queued import must not cross a switch.
	var gate sync.RWMutex
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			if r.URL.Path == "/events" {
				gate.Lock()
				defer gate.Unlock()
			} else if r.URL.Path != "/library" && r.URL.Path != "/desktop" && r.URL.Path != "/quit" {
				gate.RLock()
				defer gate.RUnlock()
			}
		}
		mux.ServeHTTP(w, r)
	})
}
func main() {
	runtime.LockOSThread()
	if len(os.Args) > 1 && strings.HasPrefix(os.Args[1], "-lan-") {
		if e := serviceMain(os.Args[1:]); e != nil {
			log.Fatal(e)
		}
		return
	}
	awaitPreviousProcess()
	if e := run(); e != nil {
		log.Fatal(e)
	}
}

var version = "dev"

// Keep existing profiles in place. Their library and Syncthing settings can
// contain absolute paths, and an event may reference an external archive.
func profileDir(root string) string {
	dir := filepath.Join(root, "zockrad")
	legacy := filepath.Join(root, "wheel-of-zocken")
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		if st, err := os.Stat(legacy); err == nil && st.IsDir() {
			return legacy
		}
	}
	return dir
}

func run() error {
	showVersion := flag.Bool("version", false, "Build-Version ausgeben")
	base, e := os.UserConfigDir()
	if e != nil {
		return e
	}
	base = profileDir(base)
	dir := flag.String("event", filepath.Join(base, "event"), "Private Eventdaten")
	cache := flag.String("cache", filepath.Join(base, "client"), "Lokaler Spielcache")
	storage := flag.String("storage", "", "Verzeichnis für verschlüsselte Blöcke")
	local := flag.String("local", "127.0.0.1:0", "Lokale Oberfläche")
	host := flag.Bool("controller", false, "Controller starten")
	headless := flag.Bool("no-browser", false, "Ohne Fenster starten")
	web := flag.Bool("browser", false, "Im Standardbrowser öffnen")
	stage := flag.Bool("projector", false, "Nur die öffentliche Bühne öffnen")
	recipe := flag.String("import", "", "Spielbeschreibung (JSON) importieren, dann beenden")
	flag.Parse()
	if *showVersion {
		fmt.Println(version)
		return nil
	}
	if *stage {
		if lang := os.Getenv("ZOCKRAD_STAGE_LANGUAGE"); lang == "en" || lang == "de" {
			stageURL += "?lang=" + lang
		}
		return desktopWindow(context.Background(), windowTitle+" · Beamer", stageURL)
	}
	useSavedFolder := *storage == "" && *dir == filepath.Join(base, "event") && !*host
	if *storage == "" {
		*storage = filepath.Join(*dir, "blocks")
	}
	if *recipe != "" {
		return importGame(*dir, *storage, *recipe)
	}
	addr, _, e := net.SplitHostPort(*local)
	if e != nil || !net.ParseIP(addr).IsLoopback() {
		return errors.New("Lokale Oberfläche benötigt Loopback-Adresse")
	}
	if *cache, e = filepath.Abs(*cache); e != nil {
		return e
	}
	if e = os.MkdirAll(*cache, 0700); e != nil {
		return e
	}
	c := &Client{cache: *cache, status: map[string]Status{}, verified: map[string]bool{}, gameURLs: map[string]string{}}
	if b, e := os.ReadFile(filepath.Join(*cache, "identity.json")); e == nil {
		if e = json.Unmarshal(b, &c.link); e != nil {
			return e
		}
	}
	internet, e := openPreshare(*cache)
	if e != nil {
		return e
	}
	for _, baseDir := range []locations.BaseDirEnum{locations.ConfigBaseDir, locations.DataBaseDir} {
		if err := locations.SetBaseDir(baseDir, filepath.Join(internet.root, "engine")); err != nil {
			return err
		}
	}
	c.internet = internet
	if e = c.loadLibrary(); e != nil {
		return e
	}
	if internet.active() {
		if e = internet.apply(); e != nil {
			log.Print(e)
		}
	}
	defer func() { internet.mu.Lock(); internet.stopLocked(); internet.mu.Unlock() }()
	a := App{internet: internet, client: c, dir: *dir, storage: *storage}
	_, relayErr := os.Stat(filepath.Join(c.cache, "disable-public-relays"))
	a.relayOff.Store(!os.IsNotExist(relayErr))
	if useSavedFolder {
		var f eventFolder
		if b, err := os.ReadFile(a.folderPreference()); err == nil && json.Unmarshal(b, &f) == nil {
			if err = a.useFolder(f, false); err != nil {
				log.Print(err)
			}
		}
	}
	a.staging, _ = os.MkdirTemp("", "zockrad-studio-")
	if a.staging != "" {
		defer os.RemoveAll(a.staging)
	}
	defer a.free.shutdown()
	defer internetEvents.disconnect()
	defer func() {
		a.mu.Lock()
		defer a.mu.Unlock()
		a.unpublish()
		if a.host != nil {
			a.host.stopMatch()
		}
	}()
	go func() { h := detectHardware(); c.hardware.Store(&h) }()
	if *host {
		if e = a.hostEvent(); e != nil {
			return e
		}
	}
	ln, e := net.Listen("tcp", *local)
	if e != nil {
		return e
	}
	address := "http://" + ln.Addr().String()
	fmt.Println("Zockrad ·", address)

	syncCtx, cancelSync := context.WithCancel(context.Background())
	var syncing sync.WaitGroup
	syncing.Go(func() { c.syncLoop(syncCtx) })
	syncing.Go(func() { a.reportLoop(syncCtx) })
	syncing.Go(func() { c.measure(syncCtx) })
	defer func() { cancelSync(); syncing.Wait() }()
	server := http.Server{}
	stopped := make(chan struct{})
	a.stop = sync.OnceFunc(func() { defer close(stopped); _ = server.Shutdown(context.Background()) })
	ctx, cleanup := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cleanup()
	go a.overlay.watch(ctx.Done(), internet)
	defer func() { a.overlay.mu.Lock(); defer a.overlay.mu.Unlock(); a.overlay.close() }()
	go func() {
		select {
		case <-ctx.Done():
			a.stop()
		case <-stopped:
		}
	}()
	if !*headless && !*web {
		a.desktop = ctx
	}
	server.Handler = guard(a.local(), strings.TrimPrefix(address, "http://"))
	served := make(chan error, 1)
	go func() { served <- server.Serve(ln); cleanup() }()
	if a.desktop != nil {
		if err := desktopWindow(ctx, windowTitle, address+"?desktop=1"); err == nil {
			a.stop()
		} else {
			log.Printf("Desktop nicht verfügbar (%v), öffne Browser", err)
			*web = true
		}
	}
	if *web && !*headless {
		if err := browser(address); err != nil {
			a.stop()
			return err
		}
	}
	e = <-served
	if errors.Is(e, http.ErrServerClosed) {
		<-stopped
		return nil
	}
	return e
}
