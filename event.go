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
}
type Event struct {
	ID, Phase, Scheme string
	Round, Winner     int
	Start, Until      int64
	Selected          string
	Seen              map[string]bool
	Players           []Player
	Credentials       map[string]string
	Games             []Game
}
type Host struct {
	mu           sync.Mutex
	E            Event
	dir, storage string
	peers        map[string]peer
	arcade       Arena
}
type Action struct {
	Op, Name, ID, Scheme string
	Seconds, Team        int
}

func (h *Host) persist() error { return saveJSON(filepath.Join(h.dir, "event.json"), h.E) }
func (h *Host) transaction(f func() error) error {
	old, _ := json.Marshal(h.E)
	e := f()
	if e == nil {
		e = h.persist()
	}
	if e != nil {
		h.E = Event{}
		_ = json.Unmarshal(old, &h.E)
	}
	return e
}
func loadHost(dir, storage string) (*Host, error) {
	h := &Host{dir: dir, storage: storage, peers: map[string]peer{}}
	b, e := os.ReadFile(filepath.Join(dir, "event.json"))
	if e == nil {
		if err := json.Unmarshal(b, &h.E); err != nil {
			return nil, err
		}
		for i := range h.E.Games {
			g := &h.E.Games[i]
			if (g.Name == "Signaljagd" || g.Name == "Codeknacker") && g.Requirements == "Browser · Maus oder Touch · 128 MB freier RAM" && g.Packages["web"].Runner == "web" && g.Minimum == nil {
				g.Requirements = demoRequirements
				g.Minimum = demoMinimum()
			}
		}
		return h, nil
	}
	if !os.IsNotExist(e) {
		return nil, e
	}
	games, e := demoGames(storage)
	if e != nil {
		return nil, e
	}
	h.E = Event{ID: token(), Phase: "lobby", Scheme: "flat", Round: 1, Seen: map[string]bool{}, Credentials: map[string]string{}, Games: games}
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
			order := make([]int, len(h.E.Players))
			for i := range order {
				j := pick(i + 1)
				order[i] = order[j]
				order[j] = i
			}
			for i, j := range order {
				h.E.Players[j].Team = i%g.Teams + 1
			}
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
	if id := h.E.Credentials[credential]; id != "" {
		return id, nil
	}
	if h.E.Phase != "lobby" {
		return "", errors.New("Beitritt ist in der Lobby zwischen zwei Runden möglich.")
	}
	name = strings.TrimSpace(name)
	if !h.nameOK(name, "") || len(credential) != 48 {
		return "", errors.New("Bitte einen freien Namen mit 1–32 Zeichen wählen.")
	}
	id := token()[:12]
	return id, h.transaction(func() error {
		h.E.Players = append(h.E.Players, Player{ID: id, Name: name})
		h.E.Credentials[credential] = id
		return nil
	})
}
func (h *Host) act(a Action) error {
	return h.transaction(func() error {
		e := &h.E
		switch a.Op {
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
			if e.Phase == "lobby" && e.Round == 1 && (a.Scheme == "flat" || a.Scheme == "rising") {
				e.Scheme = a.Scheme
				return nil
			}
		case "spin":
			if e.Phase != "lobby" {
				break
			}
			var candidates []Game
			for _, g := range e.Games {
				n := len(e.Players)
				if !e.Seen[g.Alias] && n >= g.Teams*g.MinPerTeam && n <= g.Teams*g.MaxPerTeam {
					candidates = append(candidates, g)
				}
			}
			if len(candidates) == 0 {
				return fmt.Errorf("Kein ausstehendes Spiel passt zur Spielerzahl.")
			}
			e.Selected = candidates[pick(len(candidates))].Alias
			e.Phase = "spin"
			e.Start = now() + 800
			e.Until = e.Start + 5000
			return nil
		case "practice":
			if e.Phase == "brief" && a.Seconds >= 1 && a.Seconds <= 3600 {
				e.Phase = "practice"
				e.Until = now() + int64(a.Seconds)*1000
				return nil
			}
		case "match":
			if e.Phase == "ready" {
				e.Phase = "match"
				h.arcade = Arena{}
				return nil
			}
		case "win":
			if e.Phase == "match" && a.Team >= 1 && a.Team <= h.current().Teams {
				points := 1
				if e.Scheme == "rising" {
					points = e.Round
				}
				for i, p := range e.Players {
					if p.Team == a.Team {
						e.Players[i].Points += points
					}
				}
				e.Winner = a.Team
				e.Start = now() + 700
				e.Phase = "winner"
				return nil
			}
		case "next":
			if e.Phase == "winner" {
				for i := range e.Players {
					e.Players[i].Team = 0
				}
				e.Winner = 0
				e.Selected = ""
				if len(e.Seen) == len(e.Games) {
					e.Phase = "finished"
				} else {
					e.Phase = "lobby"
					e.Round++
				}
				return nil
			}
		}
		return errors.New("Aktion ist in dieser Phase ungültig.")
	})
}

type Card struct {
	Minimum                       *Minimum `json:",omitempty"`
	Available                     *bool    `json:",omitempty"`
	SourceURL                     string   `json:",omitempty"`
	Alias, Requirements           string
	Name, Rules, Cover            string             `json:",omitempty"`
	Teams, MinPerTeam, MaxPerTeam int                `json:",omitempty"`
	Packages                      map[string]Package `json:",omitempty"`
}
type View struct {
	ID, Phase, Scheme, Selected string
	Round, Winner               int
	Start, Until, Now           int64
	Players                     []Player
	Games                       []Card
}

func (h *Host) view(platform string, member bool) View {
	e := h.E
	v := View{ID: e.ID, Phase: e.Phase, Scheme: e.Scheme, Selected: e.Selected, Round: e.Round, Winner: e.Winner, Start: e.Start, Until: e.Until, Now: now(), Players: slices.Clone(e.Players)}
	for _, g := range e.Games {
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
		seen := e.Seen[g.Alias]
		if seen {
			c.SourceURL = g.SourceURL
			c.Name = g.Name
			c.Rules = g.Rules
			c.Cover = "/covers/" + e.ID + "/" + g.Alias
			c.Teams = g.Teams
			c.MinPerTeam = g.MinPerTeam
			c.MaxPerTeam = g.MaxPerTeam
		}
		if member {
			p, ok := g.Packages[platform]
			if !ok {
				p, ok = g.Packages["web"]
			}
			if ok {
				if !seen {
					p.Entry = ""
					p.Runner = ""
					p.Key = nil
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
