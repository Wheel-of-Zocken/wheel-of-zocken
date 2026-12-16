package main

import (
	"context"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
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
	trace := newTrace("Test")
	target, err := serverFiles(context.Background(), trace, dir, store, games[0])
	must(t, err)
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	ready := false
	must(t, runServer(ctx, trace, target, games[0].localPackage(), "first choice", func() { ready = true; cancel() }))
	text, err := trace.details(false)
	must(t, err)
	if !strings.Contains(text, "first choice") || !strings.Contains(text, "Serverzusätze") || !strings.Contains(text, "Server bereit") {
		t.Fatal(text)
	}
	if !ready {
		t.Fatal("packaged server never became ready")
	}
}

func TestLaunchProgressAndCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	trace := newTrace("test")
	meter := unpackProgress{ctx: ctx, trace: trace, total: 100}
	must(t, meter.advance(42, "data/archive"))
	first := trace.snapshot()
	trace.step("next")
	if first.Done != 42 || first.Total != 100 || first.File != "data/archive" || trace.snapshot().Done != 0 {
		t.Fatal("incorrect progress snapshot")
	}
	cancel()
	if _, err := meter.Write([]byte("next")); err != context.Canceled {
		t.Fatal("ignored cancellation")
	}
}

func TestLaunchLogBounded(t *testing.T) {
	dir := t.TempDir()
	trace := newTrace("start")
	must(t, os.WriteFile(filepath.Join(dir, "ready.log"), []byte("discard-me"+strings.Repeat("x", 32768)+"latest"), 0600))
	trace.serverLog(dir, "ready.log")
	text, err := trace.details(false)
	must(t, err)
	if !strings.HasSuffix(text, "latest") || strings.Contains(text, "discard-me") {
		t.Fatal("expected only log tail")
	}
}
