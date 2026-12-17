package main

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"unicode/utf8"
)

type GameSettings struct {
	Alias, Name, Rules            string
	Teams, MinPerTeam, MaxPerTeam int
}
type Desk struct {
	Reports       map[string]readiness
	Strict        bool
	Catalog       []catalogItem
	Managed       bool
	Server        *ServerProfile
	MatchStatus   string
	MatchProgress *launchProgress
	Games         []GameSettings
	Preparing     bool
	Error         string
}

func (h *Host) desk() Desk {
	d := Desk{Reports: maps.Clone(h.reports), Strict: h.E.Strict, Catalog: h.catalogState().Items, Preparing: h.preparing, Error: h.preparationError}
	if g := h.current(); g != nil && g.localPackage().server() != nil && h.E.Seen[g.Alias] && h.E.Phase != "spin" {
		d.Server = g.localPackage().server()
		d.MatchStatus = h.matchError
	}
	if h.match != nil {
		d.MatchStatus = h.match.status
		d.Managed = true
		if !h.match.ready {
			d.MatchProgress = h.matchTrace.snapshot()
		}
	}
	for _, g := range h.E.Games {
		d.Games = append(d.Games, GameSettings{g.Alias, g.Name, g.Rules, g.Teams, g.MinPerTeam, g.MaxPerTeam})
	}
	return d
}
func (e *Event) activeCount() int {
	n := 0
	for _, p := range e.Players {
		if !p.Benched {
			n++
		}
	}
	return n
}
func (g *Game) fits(n int) bool { return n >= g.Teams*g.MinPerTeam && n <= g.Teams*g.MaxPerTeam }
func (e *Event) shuffle(g *Game) {
	var active []int
	for i, p := range e.Players {
		e.Players[i].Team = 0
		if !p.Benched {
			j := pick(len(active) + 1)
			active = append(active, i)
			active[j], active[len(active)-1] = active[len(active)-1], active[j]
		}
	}
	for i, j := range active {
		e.Players[j].Team = i%g.Teams + 1
	}
}
func (e *Event) clearRound() {
	e.Selected = ""
	e.Server = ""
	e.Winner = 0
	e.Until = 0
	e.Start = 0
	e.PausedMS = 0
	e.Award = 0
	e.Prize = 0
	e.MatchStart = 0
	e.Recipients = nil
	for i := range e.Players {
		e.Players[i].Team = 0
	}
}
func (e *Event) roundValue() int {
	if e.Prize > 0 {
		return e.Prize
	}
	if e.Scheme == "rising" {
		return e.Round
	}
	return 1
}

// remainingPool counts each round once per potential winner. A game leaves
// the draw on reveal, but remains winnable until the result is recorded.
// Simulate future rounds on a copy so a custom prize only applies once.
func (e Event) remainingPool() (rounds, points int) {
	if e.Phase == "finished" {
		return 0, 0
	}
	for _, g := range e.Games {
		if !e.Seen[g.Alias] {
			rounds++
		}
	}
	if e.Phase == "winner" {
		e.Round++
		e.Prize = 0
	} else if e.Selected != "" && e.Seen[e.Selected] {
		rounds++ // includes a manually selected replay
	}
	for range rounds {
		points += e.roundValue()
		e.Round++
		e.Prize = 0
	}
	return rounds, points
}

func (e *Event) validTeams(g *Game) error {
	counts := make([]int, g.Teams)
	for _, p := range e.Players {
		if p.Benched {
			continue
		}
		if p.Team < 1 || p.Team > g.Teams {
			return errors.New("Aktive Spieler zuerst einem Team zuweisen")
		}
		counts[p.Team-1]++
	}
	for i, n := range counts {
		if n < g.MinPerTeam || n > g.MaxPerTeam {
			return fmt.Errorf("Team %d benötigt %d–%d Spieler", i+1, g.MinPerTeam, g.MaxPerTeam)
		}
	}
	return nil
}
func (e *Event) undoAward() {
	for i, p := range e.Players {
		if slices.Contains(e.Recipients, p.ID) {
			e.Players[i].Points -= e.Award
		}
	}
	e.Recipients = nil
	e.Award = 0
	e.Winner = 0
}
func (e *Event) player(id string) *Player {
	for i := range e.Players {
		if e.Players[i].ID == id {
			return &e.Players[i]
		}
	}
	return nil
}
func (h *Host) moderate(a Action) error {
	e := &h.E
	phase := e.Phase
	g := h.current()
	switch a.Op {
	case "prize":
		if phase != "winner" && a.Value >= 0 && a.Value <= 10000 {
			e.Prize = a.Value
			return nil
		}
	case "points":
		p := e.player(a.ID)
		if p != nil && a.Value >= -100000000 && a.Value <= 100000000 {
			p.Points = a.Value
			return nil
		}
	case "seat":
		p := e.player(a.ID)
		if p == nil || phase == "spin" || phase == "winner" || phase == "finished" {
			break
		}
		if a.Team == -1 {
			p.Benched = true
			p.Team = 0
			return nil
		}
		if g == nil && a.Team == 0 || g != nil && a.Team >= 1 && a.Team <= g.Teams {
			p.Benched = false
			p.Team = a.Team
			return nil
		}
	case "shuffle":
		if g != nil && phase != "winner" && phase != "spin" {
			if !g.fits(e.activeCount()) {
				return errors.New("Spielerzahl passt nicht zum Teamformat")
			}
			e.shuffle(g)
			return nil
		}
	case "round":
		if phase != "winner" && a.Value >= 1 && a.Value <= 10000 {
			e.Round = a.Value
			return nil
		}
	case "joinPolicy":
		e.LateJoin = a.Enabled
		return nil
	case "server":
		if g != nil && phase != "spin" && utf8.RuneCountInString(a.Text) <= 500 {
			e.Server = strings.TrimSpace(a.Text)
			return nil
		}
	case "gameSettings":
		if a.Teams < 1 || a.Teams > 32 || a.MinPerTeam < 1 || a.MaxPerTeam < a.MinPerTeam || a.MaxPerTeam > 256 || strings.TrimSpace(a.Text) == "" || utf8.RuneCountInString(a.Text) > 2000 {
			break
		}
		for i := range e.Games {
			game := &e.Games[i]
			if game.Alias != a.Alias {
				continue
			}
			if game == g && (phase == "spin" || phase == "winner") {
				break
			}
			if game == g && game.Teams != a.Teams {
				if phase == "match" {
					return errors.New("Match vor Änderung der Teamanzahl abbrechen")
				}
				for j, p := range e.Players {
					if p.Team > a.Teams {
						e.Players[j].Team = 0
					}
				}
			}
			game.Rules = strings.TrimSpace(a.Text)
			game.Teams = a.Teams
			game.MinPerTeam = a.MinPerTeam
			game.MaxPerTeam = a.MaxPerTeam
			return nil
		}
	case "pause":
		if phase == "practice" {
			e.PausedMS = max(1, e.Until-now())
			e.Until = 0
			e.Phase = "paused"
			return nil
		}
	case "resume":
		if phase == "paused" {
			e.Until = now() + e.PausedMS
			e.PausedMS = 0
			e.Phase = "practice"
			return nil
		}
	case "cancelTimer", "skipTimer":
		if phase == "practice" || phase == "paused" || phase == "brief" || phase == "ready" {
			e.Phase = "brief"
			if a.Op == "skipTimer" {
				e.Phase = "ready"
			}
			e.Until = 0
			e.PausedMS = 0
			return nil
		}
	case "abortMatch":
		if phase == "match" {
			e.Phase = "ready"
			return nil
		}
	case "restartMatch":
		if phase == "match" {
			if err := e.validTeams(g); err != nil {
				return err
			}
			e.MatchStart = now()
			return nil
		}
	case "undoWin":
		if phase == "winner" {
			if len(e.History) > 0 {
				e.History = e.History[:len(e.History)-1]
			}
			e.undoAward()
			e.Phase = "match"
			return nil
		}
	case "cancelRound":
		if phase != "lobby" && phase != "finished" && phase != "winner" {
			e.clearRound()
			e.Phase = "lobby"
			return nil
		}
	case "finish":
		if phase == "lobby" || phase == "winner" {
			e.clearRound()
			e.Phase = "finished"
			return nil
		}
	case "reopen":
		if phase == "finished" {
			e.clearRound()
			e.Phase = "lobby"
			return nil
		}
	}
	return errors.New("Aktion oder Wert ist in dieser Phase ungültig.")
}
