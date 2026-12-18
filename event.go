package main

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

func imageURI(b []byte, kind string) string {
	return "data:" + kind + ";base64," + base64.StdEncoding.EncodeToString(b)
}
func now() int64    { return time.Now().UnixMilli() }
func token() string { return hex.EncodeToString(randomBytes(24)) }
func pick(n int) int {
	x, e := rand.Int(rand.Reader, big.NewInt(int64(n)))
	if e != nil {
		panic(e)
	}
	return int(x.Int64())
}

type Player struct {
	ID, Name     string
	Points, Team int
	Benched      bool
}
type Show struct {
	Theme, Break string
	From, Until  int64
	Sound        bool
}
type Event struct {
	Show                   Show
	History                []resultRound
	Strict                 bool
	LANKeys                map[string][]byte `json:",omitempty"`
	Prize                  int
	MatchStart             int64
	Revision               int64
	Server                 string
	LateJoin               bool
	PausedMS               int64
	PracticeSeconds, Award int
	Recipients             []string
	ID, Phase, Scheme      string
	Round, Winner          int
	Start, Until           int64
	Selected               string
	Seen                   map[string]bool
	Players                []Player
	Credentials            map[string]string
	Games                  []Game
}
type Host struct {
	reports                  map[string]readiness
	match                    *matchServer
	matchError               string
	matchTrace               *launchTrace
	overlay                  *overlay
	catalog                  []Game
	preparing                bool
	preparationError         string
	mu                       sync.Mutex
	E                        Event
	dir, storage, catalogDir string
	transfer                 *preshare
	archives                 map[string]*lanArchive
}
type Action struct {
	Op, Name, ID, Scheme                                string
	Seconds, Team, Value, Teams, MinPerTeam, MaxPerTeam int
	Enabled                                             bool
	Alias, Text                                         string
	Revision                                            *int64
}

func (h *Host) persist() error { return saveJSON(filepath.Join(h.dir, "event.json"), h.E) }
func (h *Host) transaction(f func() error) error {
	old, _ := json.Marshal(h.E)
	e := f()
	if e == nil {
		h.E.Revision++
		e = h.persist()
	}
	if e != nil {
		h.E = Event{}
		_ = json.Unmarshal(old, &h.E)
	}
	if e == nil && h.match != nil && h.E.Selected != h.match.alias {
		h.match.cancel()
	}
	return e
}
func loadHost(dir, storage string) (*Host, error) {
	h := &Host{dir: dir, storage: storage, archives: map[string]*lanArchive{}}
	b, e := os.ReadFile(filepath.Join(dir, "event.json"))
	if e == nil {
		if err := json.Unmarshal(b, &h.E); err != nil {
			return nil, err
		}
		if h.E.Phase == "winner" && h.E.Award == 0 {
			h.E.Award = h.E.roundValue()
			for _, p := range h.E.Players {
				if p.Team == h.E.Winner {
					h.E.Recipients = append(h.E.Recipients, p.ID)
				}
			}
		}
		return h, h.loadCatalog()
	}
	if !os.IsNotExist(e) {
		return nil, e
	}
	h.E = Event{ID: token(), Phase: "lobby", Scheme: "rising", Round: 1, Seen: map[string]bool{}, Credentials: map[string]string{}}
	if err := h.loadCatalog(); err != nil {
		return nil, err
	}
	return h, h.persist()
}
func (h *Host) current() *Game {
	for i := range h.E.Games {
		if h.E.Games[i].Alias == h.E.Selected {
			return &h.E.Games[i]
		}
	}
	return nil
}
func (h *Host) advance() error {
	if h.E.Until == 0 || now() < h.E.Until {
		return nil
	}
	return h.transaction(func() error {
		switch h.E.Phase {
		case "spin":
			g := h.current()
			h.E.Seen[g.Alias] = true
			h.E.shuffle(g)
			h.E.Phase = "brief"
		case "practice":
			h.E.Phase = "ready"
		}
		h.E.Until = 0
		return nil
	})
}
func (h *Host) nameOK(name, except string) bool {
	if utf8.RuneCountInString(name) < 1 || utf8.RuneCountInString(name) > 32 {
		return false
	}
	for _, p := range h.E.Players {
		if p.ID != except && strings.EqualFold(name, p.Name) {
			return false
		}
	}
	return true
}
func (h *Host) join(name, credential string) (string, error) {
	return h.joinDevice(name, credential, nil)
}
func (h *Host) joinDevice(name, credential string, pub []byte) (string, error) {
	if len(pub) != 0 && len(pub) != 32 {
		return "", errors.New("Ungültiger Geräteschlüssel")
	}
	if id := h.E.Credentials[credential]; id != "" {
		return id, nil
	}
	if h.preparing || len(h.E.Games) == 0 {
		return "", errors.New("Die Regie bereitet die Spielsammlung vor.")
	}
	if h.E.Phase != "lobby" && (!h.E.LateJoin || h.E.Phase == "finished") {
		return "", errors.New("Beitritt ist in der Lobby zwischen zwei Runden möglich.")
	}
	name = strings.TrimSpace(name)
	if !h.nameOK(name, "") || len(credential) != 48 {
		return "", errors.New("Bitte einen freien Namen mit 1–32 Zeichen wählen.")
	}
	id := token()[:12]
	return id, h.transaction(func() error {
		h.E.Players = append(h.E.Players, Player{ID: id, Name: name, Benched: h.E.Phase != "lobby"})
		h.E.Credentials[credential] = id
		if len(pub) == 32 {
			if h.E.LANKeys == nil {
				h.E.LANKeys = map[string][]byte{}
			}
			h.E.LANKeys[id] = pub
		}
		return nil
	})
}
func (h *Host) act(a Action) error {
	if h.preparing {
		return errors.New("Eventspiele werden vorbereitet")
	}
	if a.Revision != nil && *a.Revision != h.E.Revision {
		return errors.New("Event hat sich geändert. Bitte erneut prüfen.")
	}
	if a.Op == "undo" {
		return h.undo()
	}
	old := h.E.Revision
	before, _ := json.Marshal(h.E)
	err := h.transaction(func() error {
		e := &h.E
		switch a.Op {
		case "strict":
			e.Strict = a.Enabled
			return nil
		case "show":
			if len(a.Text) > 320 || a.Seconds < 0 || a.Seconds > 86400 || a.Value < 0 || a.Value > 86400 || !slices.Contains([]string{"", "sunset", "ice"}, a.Name) {
				break
			}
			e.Show = Show{Theme: a.Name, Sound: a.Enabled, Break: a.Text}
			if a.Seconds > 0 {
				e.Show.From = now() + int64(a.Value)*1000
				e.Show.Until = e.Show.From + int64(a.Seconds)*1000
			}
			return nil
		case "rename":
			name := strings.TrimSpace(a.Name)
			if !h.nameOK(name, a.ID) {
				break
			}
			for i, p := range e.Players {
				if p.ID == a.ID {
					e.Players[i].Name = name
					return nil
				}
			}
		case "scheme":
			if a.Scheme == "flat" || a.Scheme == "rising" {
				e.Scheme = a.Scheme
				return nil
			}
		case "spin":
			if e.Phase != "lobby" {
				break
			}
			var candidates []Game
			for _, g := range e.Games {
				if ((a.Alias == "" && !e.Seen[g.Alias]) || a.Alias == g.Alias) && (!e.Strict || h.ready(g.Alias)) && g.fits(e.activeCount()) {
					candidates = append(candidates, g)
				}
			}
			if len(candidates) == 0 {
				return fmt.Errorf("Kein Spiel passt zur Spielerzahl und zum Bereitschaftsfilter.")
			}
			e.Selected = candidates[pick(len(candidates))].Alias
			e.Phase = "spin"
			e.Start = now() + 800
			e.Until = e.Start + 5000
			return nil
		case "practice":
			if (e.Phase == "brief" || e.Phase == "practice" || e.Phase == "ready" || e.Phase == "paused") && a.Seconds >= 1 && a.Seconds <= 3600 {
				e.PracticeSeconds = a.Seconds
				e.PausedMS = 0
				e.Phase = "practice"
				e.Until = now() + int64(a.Seconds)*1000
				return nil
			}
		case "match":
			if e.Phase == "ready" {
				if err := e.validTeams(h.current()); err != nil {
					return err
				}
				e.MatchStart = now()
				e.Phase = "match"
				return nil
			}
		case "win":
			if e.Phase == "match" && a.Team >= 1 && a.Team <= h.current().Teams {
				e.Award = e.roundValue()
				e.Recipients = nil
				for i, p := range e.Players {
					if p.Team == a.Team && !p.Benched {
						e.Players[i].Points += e.Award
						e.Recipients = append(e.Recipients, p.ID)
					}
				}
				if len(e.Recipients) == 0 {
					return errors.New("Das Siegerteam ist leer")
				}
				e.History = append(e.History, resultRound{e.Round, a.Team, e.Award, e.Selected, slices.Clone(e.Recipients), now() - e.MatchStart})
				e.Winner = a.Team
				e.Start = now() + 700
				e.Phase = "winner"
				return nil
			}
		case "next":
			if e.Phase == "winner" {
				e.clearRound()
				if len(e.Seen) == len(e.Games) {
					e.Phase = "finished"
				} else {
					e.Phase = "lobby"
					e.Round++
				}
				return nil
			}
		}
		return h.moderate(a)
	})
	if err == nil && h.E.Revision == old+1 {
		_ = saveJSON(filepath.Join(h.dir, "undo.json"), json.RawMessage(before))
	}
	return err
}

type Card struct {
	Mods                          *Package `json:",omitempty"`
	Minimum                       *Minimum `json:",omitempty"`
	Available                     *bool    `json:",omitempty"`
	SourceURL                     string   `json:",omitempty"`
	Alias, Requirements           string
	Name, Rules, Cover, Poster    string             `json:",omitempty"`
	Teams, MinPerTeam, MaxPerTeam int                `json:",omitempty"`
	Packages                      map[string]Package `json:",omitempty"`
}
type lobbyConnection struct {
	Route   string
	Latency int64
}

// The lobby shares only the event path and round trip to the controller.
// Omit expired reports rather than retaining a disconnected player's ping.
func (h *Host) lobbyConnections(v View) map[string]lobbyConnection {
	if v.Phase != "lobby" {
		return nil
	}
	connections := make(map[string]lobbyConnection)
	for _, p := range v.Players {
		r, ok := h.reports[p.ID]
		if !ok || v.Now-r.At > 15000 {
			continue
		}
		route := "lan"
		if r.Remote {
			route = r.Route
		} else if r.Virtual {
			route = "virtual"
		}
		connections[p.ID] = lobbyConnection{Route: route, Latency: max(0, r.Latency)}
	}
	return connections
}

type View struct {
	Connections                      map[string]lobbyConnection `json:",omitempty"`
	Show                             Show
	History                          []resultRound
	RemainingRounds, RemainingPoints int
	ManagedServer                    bool   `json:",omitempty"`
	LANOffer                         []byte `json:",omitempty"`
	MatchStart                       int64
	Prize                            int
	Revision                         int64
	Server                           string
	LateJoin                         bool
	PausedMS                         int64
	PracticeSeconds, Award           int
	ID, Phase, Scheme, Selected      string
	Round, Winner                    int
	Start, Until, Now                int64
	Players                          []Player
	Games                            []Card
}

func (g Game) requirementsCard(platform string) Card {
	c := Card{Alias: g.Alias, Requirements: g.Requirements}
	if platform != "" {
		key := platform
		if _, ok := g.Packages[key]; !ok {
			key = "web"
		}
		_, available := g.Packages[key]
		c.Available = &available
		if m, ok := g.Minimum[key]; ok {
			c.Minimum = &m
		}
	}
	return c
}
func (h *Host) view(platform string, member bool) View {
	e := h.E
	v := View{Show: e.Show, History: slices.Clone(e.History), MatchStart: e.MatchStart,
		Prize: e.Prize, Revision: e.Revision, Server: e.Server, LateJoin: e.LateJoin, PausedMS: e.PausedMS, PracticeSeconds: e.PracticeSeconds, Award: e.Award, ID: e.ID, Phase: e.Phase, Scheme: e.Scheme, Selected: e.Selected, Round: e.Round, Winner: e.Winner, Start: e.Start, Until: e.Until, Now: now(), Players: slices.Clone(e.Players)}
	v.RemainingRounds, v.RemainingPoints = e.remainingPool()
	if h.match != nil && h.match.ready && h.match.alias == e.Selected {
		v.Server = h.match.address
		v.ManagedServer = true
	}
	for _, g := range e.Games {
		c := g.requirementsCard(platform)
		seen := e.Seen[g.Alias]
		if seen {
			c.SourceURL = g.SourceURL
			c.Name = g.Name
			c.Rules = g.Rules
			c.Cover = "/covers/" + e.ID + "/" + g.Alias
			if g.Poster != "" {
				c.Poster = "/posters/" + e.ID + "/" + g.Alias
			}
			c.Teams = g.Teams
			c.MinPerTeam = g.MinPerTeam
			c.MaxPerTeam = g.MaxPerTeam
		}
		if member {
			if seen {
				c.Mods = g.Mods
			}
			p, ok := g.Packages[platform]
			if !ok {
				p, ok = g.Packages["web"]
			}
			if ok {
				if !seen {
					p.Mode = ""
					p.Profile = nil
					p.Entry = ""
					p.Runner = ""
					p.Key = nil
					if p.Runtime != nil {
						copy := *p.Runtime
						copy.Key = nil
						copy.Entry = ""
						p.Runtime = &copy
					}
					if p.Shared != nil {
						copy := *p.Shared
						copy.Key = nil
						copy.Entry = ""
						p.Shared = &copy
					}
				}
				c.Packages = map[string]Package{"local": p}
			}
		}
		v.Games = append(v.Games, c)
	}
	return v
}
func respond(w http.ResponseWriter, v any, e error) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	if e != nil {
		w.WriteHeader(400)
		v = map[string]string{"error": e.Error()}
	}
	_ = json.NewEncoder(w).Encode(v)
}
func readBody(w http.ResponseWriter, r *http.Request, v any) error {
	return json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192)).Decode(v)
}
