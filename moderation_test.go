package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLiveCorrections(t *testing.T) {
	dir, storage := t.TempDir(), t.TempDir()
	h, err := preparedHost(dir, storage)
	must(t, err)
	act := func(a Action) { t.Helper(); must(t, h.act(a)) }
	id, err := h.join("Ada", token())
	must(t, err)
	_, err = h.join("Miro", token())
	must(t, err)
	act(Action{Op: "spin"})
	act(Action{Op: "cancelRound"})
	if len(h.E.Seen) != 0 {
		t.Fatal("cancelled spin unveiled game")
	}
	alias := h.E.Games[1].Alias
	act(Action{Op: "spin", Alias: alias})
	h.E.Until = now() - 1
	must(t, h.advance())
	act(Action{Op: "joinPolicy", Enabled: true})
	late, err := h.join("Finn", token())
	must(t, err)
	if !h.E.player(late).Benched {
		t.Fatal("late player entered a team")
	}
	act(Action{Op: "gameSettings", Alias: alias, Text: "Neue Regeln", Teams: 2, MinPerTeam: 1, MaxPerTeam: 8})
	act(Action{Op: "seat", ID: late, Team: 1})
	act(Action{Op: "shuffle"})
	act(Action{Op: "server", Text: "lan-pc:8303"})
	act(Action{Op: "points", ID: id, Value: 12})
	act(Action{Op: "practice", Seconds: 20})
	act(Action{Op: "pause"})
	if h.E.PausedMS <= 0 || h.E.Until != 0 {
		t.Fatal("countdown did not pause")
	}
	h, err = loadHost(dir, storage)
	must(t, err)
	act(Action{Op: "resume"})
	act(Action{Op: "practice", Seconds: 40})
	act(Action{Op: "cancelTimer"})
	act(Action{Op: "skipTimer"})
	act(Action{Op: "match"})
	act(Action{Op: "restartMatch"})
	act(Action{Op: "abortMatch"})
	if h.E.Winner != 0 || h.E.Phase != "ready" {
		t.Fatal("abort awarded result")
	}
	act(Action{Op: "match"})
	act(Action{Op: "round", Value: 5})
	act(Action{Op: "prize", Value: 3})
	team := h.E.player(id).Team
	act(Action{Op: "win", Team: team})
	if h.E.player(id).Points != 15 {
		t.Fatal("round prize was not awarded")
	}
	act(Action{Op: "scheme", Scheme: "rising"})
	h, err = loadHost(dir, storage)
	must(t, err)
	act(Action{Op: "undoWin"})
	if h.E.player(id).Points != 12 || h.E.Phase != "match" {
		t.Fatal("incorrect award reversal")
	}
	act(Action{Op: "prize", Value: 0})
	act(Action{Op: "win", Team: team})
	if h.E.player(id).Points != 17 {
		t.Fatal("replacement result")
	}
	act(Action{Op: "next"})
	act(Action{Op: "spin", Alias: alias})
	h.E.Until = now() - 1
	must(t, h.advance())
	act(Action{Op: "cancelRound"})
	act(Action{Op: "finish"})
	act(Action{Op: "reopen"})
	old := h.E.Revision - 1
	if h.act(Action{Op: "points", ID: id, Value: 0, Revision: &old}) == nil || h.E.player(id).Points != 17 {
		t.Fatal("stale edit applied")
	}
	if !h.E.Seen[alias] || h.E.Server != "" || h.E.Phase != "lobby" {
		t.Fatal("bad resumed lobby")
	}
}
func TestNewArchiveIsEmpty(t *testing.T) {
	h, err := loadHost(t.TempDir(), t.TempDir())
	must(t, err)
	if len(h.E.Games) != 0 {
		t.Fatal("unexpected preinstalled games")
	}
	if _, err = h.join("Someone", token()); err == nil {
		t.Fatal("joined unprepared archive")
	}
}
func TestOfficialPCArchive(t *testing.T) {
	if os.Getenv("WOZ_VERIFY_UPSTREAM") != "1" {
		t.Skip("Optional upstream download check")
	}
	store := t.TempDir()
	games, err := preparePCGames(store)
	must(t, err)
	if len(games) != 2 {
		t.Fatal("missing native games")
	}
	for _, g := range games {
		p := g.Packages["windows"]
		dir := filepath.Join(t.TempDir(), "pc")
		must(t, install(p, store, dir))
		b, err := os.ReadFile(filepath.Join(dir, p.Entry))
		must(t, err)
		if len(b) < 2 || string(b[:2]) != "MZ" || p.Runner != "native" || g.Packages["linux"].Runner != "proton" {
			t.Fatal("expected portable Windows binary", g.Name)
		}
	}
}
