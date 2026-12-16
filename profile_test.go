package main

import (
	"context"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestProfileArguments(t *testing.T) {
	p := Package{Profile: &LaunchProfile{JoinArgs: []string{"connect to", "{address}", "{host}", "{port}", "$HOME"}}}
	if !slices.Equal(p.joinArgs("::1", "1234"), []string{"connect to", "[::1]:1234", "::1", "1234", "$HOME"}) {
		t.Fatal("changed argument boundaries")
	}
	for _, s := range []ServerProfile{
		{Entry: "../host", Port: 9000}, {Entry: "host", Port: 65536}, {Entry: "host", Port: 8000, Protocol: "http"},
		{Entry: "host", Port: 8000, Args: []string{"{choice}"}}, {Entry: "host", Port: 8000, ReadyLog: "../log", ReadyContains: []string{"ok"}},
	} {
		if s.validate() == nil {
			t.Fatalf("invalid server allowed: %+v", s)
		}
	}
}

func TestPackagedServer(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX fixture")
	}
	dir, store := t.TempDir(), t.TempDir()
	for _, d := range []string{"client", "extra"} {
		must(t, os.Mkdir(filepath.Join(dir, d), 0700))
	}
	must(t, os.WriteFile(filepath.Join(dir, "cover.png"), []byte("\x89PNG\r\n\x1a\n"), 0600))
	must(t, os.WriteFile(filepath.Join(dir, "client", "play"), []byte("#!/bin/sh\nexit 0\n"), 0700))
	must(t, os.WriteFile(filepath.Join(dir, "extra", "host"), []byte(`#!/bin/sh
echo "$1 $2" > ready.log
exec sleep 20
`), 0700))
	l, err := net.Listen("tcp4", ":0")
	must(t, err)
	port := l.Addr().(*net.TCPAddr).Port
	must(t, l.Close())
	s := &ServerProfile{Entry: "host", Port: port, Protocol: "tcp", Args: []string{"{choice}", "{port}"}, Choices: []string{"first choice"}, ReadyLog: "ready.log", ReadyContains: []string{"{choice} {port}"}}
	r := Recipe{Alias: "fixture", Name: "Fixture", Rules: "Play", Requirements: "64-bit", Cover: "cover.png", Teams: 2, MinPerTeam: 1, MaxPerTeam: 2, Platforms: map[string]Source{runtime.GOOS: {Directory: "client", Entry: "play"}}, ServerDirectory: "extra", Profile: &LaunchProfile{Server: s}}
	games, err := compileRecipes([]Recipe{r}, dir, store)
	must(t, err)
	target, err := serverFiles(dir, store, games[0])
	must(t, err)
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	ready := false
	must(t, runServer(ctx, target, games[0].localPackage(), "first choice", func() { ready = true; cancel() }))
	if !ready {
		t.Fatal("packaged server never became ready")
	}
}
