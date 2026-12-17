package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEventManager(t *testing.T) {
	a := App{dir: t.TempDir(), storage: t.TempDir()}
	original, err := preparedHost(a.dir, a.storage)
	must(t, err)
	must(t, original.saveCatalog(original.E.Games))
	original.E.Scheme = "flat"
	original.E.Strict = true
	original.E.Show = Show{Theme: "ice", Break: "Private", From: 1, Until: 2}
	original.E.Seen["test-a"] = true
	original.E.Players = []Player{{Name: "player", Points: 100}}
	original.E.Credentials["secret"] = "id"
	must(t, original.persist())
	must(t, a.changeEvent(eventRequest{Op: "copy", Key: originalEvent, Name: "Autumn"}))
	idx, err := a.readIndex()
	must(t, err)
	key := idx.Entries[1].Key
	must(t, a.changeEvent(eventRequest{Op: "open", Key: key}))
	h := a.host
	if a.live != nil || !a.planning || len(h.catalog) != 2 || len(h.E.Games) != 2 || h.E.Scheme != "flat" || !h.E.Strict || h.E.Show.Theme != "ice" || h.E.Show.Break != "" || len(h.E.Seen) != 0 || len(h.E.Players) != 0 || len(h.E.Credentials) != 0 || h.E.ID == original.E.ID || h.storage != original.storage {
		t.Fatal("copy must only reuse setup and packages")
	}
	must(t, h.selectGame("test-a", false))
	must(t, a.changeEvent(eventRequest{Op: "rename", Key: key, Name: "Friday"}))
	if a.changeEvent(eventRequest{Op: "new", Name: "friday"}) == nil {
		t.Fatal("duplicate name")
	}
	if a.changeEvent(eventRequest{Op: "open", Key: "../../outside"}) == nil {
		t.Fatal("unknown folder")
	}
	restart := App{dir: a.dir, storage: a.storage}
	must(t, restart.hostEvent())
	if restart.eventName != "Friday" || !restart.planning || len(restart.host.E.Games) != 1 {
		t.Fatal("private event lost after restart")
	}
	h.preparing = true
	if a.changeEvent(eventRequest{Op: "open", Key: originalEvent}) == nil {
		t.Fatal("switched during import")
	}
	h.preparing = false
	must(t, a.changeEvent(eventRequest{Op: "open", Key: originalEvent}))
	if len(a.host.E.Games) != 2 || a.host.E.Players[0].Points != 100 || !a.host.E.Seen["test-a"] {
		t.Fatal("modified original")
	}
	must(t, a.changeEvent(eventRequest{Op: "archive", Key: key}))
	if a.changeEvent(eventRequest{Op: "open", Key: key}) == nil {
		t.Fatal("opened archived event")
	}
	must(t, a.changeEvent(eventRequest{Op: "archive", Key: key}))
	must(t, a.changeEvent(eventRequest{Op: "close", Key: originalEvent}))
	if a.host != nil {
		t.Fatal("host left active")
	}
}
func TestNewPrivateEvent(t *testing.T) {
	a := App{dir: filepath.Join(t.TempDir(), "private"), storage: t.TempDir()}
	must(t, a.changeEvent(eventRequest{Op: "new", Name: "Friday"}))
	idx, err := a.readIndex()
	must(t, err)
	rows, err := a.eventRows(idx)
	must(t, err)
	if len(rows) != 1 || rows[0].Name != "Friday" || rows[0].Round != 1 || rows[0].Games != 0 {
		t.Fatal(rows)
	}
	if a.changeEvent(eventRequest{Op: "start", Key: idx.Selected}) == nil || a.live != nil {
		t.Fatal("published empty event")
	}
	must(t, a.changeEvent(eventRequest{Op: "open", Key: idx.Selected}))
	games, err := fixtureGames(a.storage)
	must(t, err)
	must(t, a.host.saveCatalog(games))
	must(t, a.changeEvent(eventRequest{Op: "new", Name: "Saturday"}))
	idx, err = a.readIndex()
	must(t, err)
	must(t, a.changeEvent(eventRequest{Op: "open", Key: idx.Entries[1].Key}))
	if len(a.host.catalog) != 2 || len(a.host.E.Games) != 0 {
		t.Fatal("catalog not shared or selection leaked")
	}
	if _, err = os.Stat(filepath.Join(a.host.dir, "catalog.json")); !os.IsNotExist(err) {
		t.Fatal("unexpected per-event catalog")
	}
}
func TestPreviousEnrollment(t *testing.T) {
	c := Client{cache: t.TempDir()}
	l := Link{Host: "http://example.test", Event: token(), Credential: token(), ID: "p"}
	must(t, saveJSON(c.eventLinkFile(l.Host, l.Event), l))
	if c.savedLink(l.Host, l.Event) != l || c.savedLink("http://other.test", l.Event).ID != "" || c.savedLink(l.Host, token()).ID != "" {
		t.Fatal("incorrect credential scope")
	}
}
func TestOpenEventFolder(t *testing.T) {
	a := App{dir: t.TempDir(), client: &Client{cache: t.TempDir()}}
	old := a.dir
	if a.useFolder(eventFolder{Path: t.TempDir()}, true) == nil || a.dir != old {
		t.Fatal("invalid folder replaced profile")
	}
	dir := t.TempDir()
	_, err := preparedHost(dir, filepath.Join(dir, "blocks"))
	must(t, err)
	must(t, a.useFolder(eventFolder{Path: dir}, true))
	if a.dir != dir || a.storage != filepath.Join(dir, "blocks") || a.host != nil || a.live != nil {
		t.Fatal("unexpected automatic hosting")
	}
	must(t, a.changeEvent(eventRequest{Op: "open", Key: originalEvent}))
	if !a.planning || len(a.host.E.Games) != 2 {
		t.Fatal("missing games")
	}
}
