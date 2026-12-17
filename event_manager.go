package main

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// The original controller directory is itself an event. All additional events
// own their credentials, undo history and runtime files, sharing only the
// controller's catalog and encrypted block store.
const originalEvent = "main"

type eventIndex struct {
	Selected string
	Private  bool
	Entries  []eventEntry
}
type eventEntry struct {
	Key, Name string
	Archived  bool
}
type eventRow struct {
	eventEntry
	Phase, Scheme         string
	Games, Players, Round int
	Current               bool
}
type eventRequest struct {
	Op, Key, Name string
	Folder        eventFolder
}
type publication struct {
	server *http.Server
	cancel context.CancelFunc
}

func (a *App) eventDir(key string) string {
	if key == originalEvent {
		return a.dir
	}
	return filepath.Join(a.dir, "events", key)
}
func (a *App) indexFile() string { return filepath.Join(a.dir, "events.json") }
func (a *App) readIndex() (eventIndex, error) {
	var idx eventIndex
	b, err := os.ReadFile(a.indexFile())
	if os.IsNotExist(err) {
		idx.Selected = originalEvent
		if _, e := os.Stat(filepath.Join(a.dir, "event.json")); e == nil {
			idx.Entries = []eventEntry{{Key: originalEvent, Name: "Zockrad"}}
		} else if !os.IsNotExist(e) {
			return idx, e
		}
		return idx, nil
	}
	if err != nil {
		return idx, err
	}
	if err = json.Unmarshal(b, &idx); err != nil {
		return idx, err
	}
	for _, e := range idx.Entries {
		if e.Key != originalEvent && !validID(e.Key) {
			return idx, errors.New("Ungültiger Eventordner")
		}
	}
	if idx.find(idx.Selected) < 0 {
		return idx, errors.New("Unbekanntes Event")
	}
	return idx, nil
}
func (idx eventIndex) find(key string) int {
	return slices.IndexFunc(idx.Entries, func(e eventEntry) bool { return e.Key == key })
}
func (a *App) loadManaged(key string) (*Host, error) {
	dir := a.eventDir(key)
	if _, err := os.Stat(filepath.Join(dir, "event.json")); err != nil {
		return nil, err
	}
	h, err := loadHost(dir, a.storage)
	if err != nil {
		return nil, err
	}
	if key != originalEvent {
		h.catalogDir = a.dir
		if err = h.loadCatalog(); err != nil {
			return nil, err
		}
	}
	return h, nil
}
func (a *App) useEvent(h *Host, key, name string) {
	h.transfer = a.internet
	h.overlay = &a.overlay
	a.host = h
	a.eventKey = key
	a.eventName = name
	a.planning = true
}
func (a *App) publish(h *Host, selection *eventIndex) error {
	ln, err := net.Listen("tcp", ":"+port)
	if err != nil {
		return err
	}
	// Do not accept joins or advertise until the selection is durable.
	if selection != nil {
		if err = saveJSON(a.indexFile(), selection); err != nil {
			ln.Close()
			return err
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	s := &http.Server{Handler: h.handler(), ReadHeaderTimeout: 10 * time.Second}
	a.live = &publication{s, cancel}
	a.planning = false
	go s.Serve(ln)
	go announce(ctx)
	return nil
}
func (a *App) unpublish() {
	if a.live == nil {
		return
	}
	for _, s := range a.remote {
		s.close()
	}
	a.remote = nil
	a.live.cancel()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if a.live.server.Shutdown(ctx) != nil {
		_ = a.live.server.Close()
	}
	a.live = nil
	a.planning = true
}
func (a *App) hostEvent() error {
	if a.host != nil {
		return nil
	}
	idx, err := a.readIndex()
	if err != nil {
		return err
	}
	if len(idx.Entries) == 0 {
		if _, err = loadHost(a.dir, a.storage); err != nil {
			return err
		}
		idx.Entries = []eventEntry{{Key: originalEvent, Name: "Zockrad"}}
	}
	h, err := a.loadManaged(idx.Selected)
	if err != nil {
		return err
	}
	entry := idx.Entries[idx.find(idx.Selected)]
	a.useEvent(h, entry.Key, entry.Name)
	if !idx.Private {
		if err = a.publish(h, nil); err != nil {
			a.host = nil
			a.planning = false
			return err
		}
	}
	return nil
}
func (a *App) eventRows(idx eventIndex) ([]eventRow, error) {
	rows := make([]eventRow, 0, len(idx.Entries))
	for _, e := range idx.Entries {
		var summary struct {
			Phase, Scheme  string
			Round          int
			Games, Players []struct{}
		}
		b, err := os.ReadFile(filepath.Join(a.eventDir(e.Key), "event.json"))
		if err != nil {
			return nil, err
		}
		if err = json.Unmarshal(b, &summary); err != nil {
			return nil, err
		}
		rows = append(rows, eventRow{e, summary.Phase, summary.Scheme, len(summary.Games), len(summary.Players), summary.Round, a.host != nil && a.eventKey == e.Key})
	}
	return rows, nil
}
func (a *App) changeEvent(in eventRequest) error {
	idx, err := a.readIndex()
	if err != nil {
		return err
	}
	i := idx.find(in.Key)
	if in.Op != "new" && i < 0 {
		return errors.New("Unbekanntes Event")
	}
	name := strings.TrimSpace(in.Name)
	if in.Op == "new" || in.Op == "copy" || in.Op == "rename" {
		if name == "" || utf8.RuneCountInString(name) > 64 || strings.IndexFunc(name, unicode.IsControl) >= 0 {
			return errors.New("Bitte einen Eventnamen mit 1–64 Zeichen wählen.")
		}
		for _, e := range idx.Entries {
			if strings.EqualFold(name, e.Name) && (in.Op != "rename" || e.Key != in.Key) {
				return errors.New("Eventname bereits vergeben")
			}
		}
	}
	switch in.Op {
	case "new", "copy":
		var source *Host
		if in.Op == "copy" {
			source, err = a.loadManaged(in.Key)
			if err != nil {
				return err
			}
		}
		key := hash([]byte(token()))
		dir := a.eventDir(key)
		h, err := loadHost(dir, a.storage)
		if err != nil {
			return err
		}
		if source != nil {
			h.E.Games = source.E.Games
			h.E.Scheme = source.E.Scheme
			h.E.Strict = source.E.Strict
			h.E.LateJoin = source.E.LateJoin
			h.E.Show = Show{Theme: source.E.Show.Theme, Sound: source.E.Show.Sound}
			if err = h.persist(); err != nil {
				return err
			}
		}
		if len(idx.Entries) == 0 {
			idx.Selected = key
			idx.Private = true
		}
		idx.Entries = append(idx.Entries, eventEntry{Key: key, Name: name})
	case "rename":
		idx.Entries[i].Name = name
	case "archive":
		if in.Key == idx.Selected {
			return errors.New("Zuerst ein anderes Event öffnen")
		}
		idx.Entries[i].Archived = !idx.Entries[i].Archived
	case "close":
		if a.host == nil || a.live != nil || in.Key != a.eventKey {
			return errors.New("Zuerst das LAN-Event stoppen")
		}
		if err = a.canSwitch(); err != nil {
			return err
		}
		a.host = nil
		a.eventKey = ""
		a.eventName = ""
		a.planning = false
		return nil
	case "stop", "open", "start":
		if in.Op == "stop" && (a.live == nil || a.eventKey != in.Key) {
			return errors.New("Kein aktives LAN-Event")
		}
		if in.Op != "stop" && a.live != nil {
			return errors.New("Zuerst das LAN-Event stoppen")
		}
		if idx.Entries[i].Archived {
			return errors.New("Event zuerst wiederherstellen")
		}
		if err = a.canSwitch(); err != nil {
			return err
		}
		h, err := a.loadManaged(in.Key)
		if err != nil {
			return err
		}
		if in.Op == "start" && len(h.E.Games) == 0 {
			return errors.New("Zuerst Spiele auswählen")
		}
		idx.Selected = in.Key
		idx.Private = in.Op != "start"
		if in.Op == "start" {
			h.transfer = a.internet
			h.overlay = &a.overlay
			if err = a.publish(h, &idx); err != nil {
				return err
			}
		} else if err = saveJSON(a.indexFile(), idx); err != nil {
			return err
		}
		if in.Op == "stop" {
			a.unpublish()
			return nil
		}
		a.useEvent(h, in.Key, idx.Entries[i].Name)
		a.planning = idx.Private
		return nil
	default:
		return errors.New("Unbekannte Aktion")
	}
	if err = saveJSON(a.indexFile(), idx); err == nil && in.Op == "rename" && a.eventKey == in.Key {
		a.eventName = name
	}
	return err
}
func (a *App) canSwitch() error {
	if a.host != nil {
		h := a.host
		h.mu.Lock()
		busy := h.preparing || h.match != nil || a.live != nil && (h.E.Phase == "spin" || h.E.Phase == "match" || h.E.Phase == "practice")
		h.mu.Unlock()
		if busy {
			return errors.New("Zuerst Import, Auslosung, Countdown, Server oder Match beenden")
		}
	}
	f := a.free.view()
	a.overlay.mu.Lock()
	connected := a.overlay.conn != nil
	a.overlay.mu.Unlock()
	if f.Client || f.Server || connected {
		return errors.New("Zuerst Generalprobe und virtuelles LAN beenden")
	}
	return nil
}
func (a *App) eventsHandler(w http.ResponseWriter, r *http.Request) {
	var in eventRequest
	if err := readBody(w, r, &in); err != nil {
		respond(w, nil, err)
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if in.Op == "folder" {
		respond(w, true, a.useFolder(in.Folder, true))
		return
	}
	if in.Op == "location" {
		respond(w, eventFolder{a.dir, a.storage}, nil)
		return
	}
	if in.Op != "list" {
		respond(w, true, a.changeEvent(in))
		return
	}
	idx, err := a.readIndex()
	if err != nil {
		respond(w, nil, err)
		return
	}
	rows, err := a.eventRows(idx)
	respond(w, rows, err)
}

// A normal desktop launch remembers a folder chosen in Events. Explicit CLI
// paths still take precedence, e.g. for dedicated controller shortcuts.
type eventFolder struct{ Path, Storage string }

func (a *App) folderPreference() string { return filepath.Join(a.client.cache, "event-folder.json") }
func (a *App) useFolder(f eventFolder, remember bool) error {
	if a.live != nil {
		return errors.New("Zuerst das LAN-Event stoppen")
	}
	if err := a.canSwitch(); err != nil {
		return err
	}
	if !filepath.IsAbs(f.Path) {
		return errors.New("Ungültiger Eventordner")
	}
	if f.Storage == "" {
		f.Storage = filepath.Join(f.Path, "blocks")
	}
	if !filepath.IsAbs(f.Storage) {
		return errors.New("Ungültiger Eventordner")
	}
	candidate := App{dir: filepath.Clean(f.Path), storage: filepath.Clean(f.Storage)}
	idx, err := candidate.readIndex()
	if err != nil {
		return err
	}
	if len(idx.Entries) == 0 {
		return errors.New("Kein Zockrad-Event in diesem Ordner")
	}
	h, err := candidate.loadManaged(idx.Selected)
	if err != nil {
		return err
	}
	if len(h.E.ID) != 48 || h.E.Seen == nil || h.E.Credentials == nil || h.E.Round < 1 {
		return errors.New("Ungültiger Eventordner")
	}
	if remember {
		if err = saveJSON(a.folderPreference(), f); err != nil {
			return err
		}
	}
	a.dir = candidate.dir
	a.storage = candidate.storage
	a.host = nil
	a.eventKey = ""
	a.eventName = ""
	a.planning = false
	return nil
}
