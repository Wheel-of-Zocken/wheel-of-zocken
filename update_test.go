package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestUpdateFeed(t *testing.T) {
	data, err := os.ReadFile("testdata/update.json")
	if err != nil {
		t.Fatal(err)
	}
	sig, err := os.ReadFile("testdata/update.json.asc")
	if err != nil {
		t.Fatal(err)
	}
	for _, system := range []string{"linux", "windows", "darwin"} {
		for _, arch := range []string{"amd64", "arm64"} {
			r, err := signedRelease(data, sig, "alpha", system, arch)
			if err != nil || r.Version != "0.0.0-alpha.56" {
				t.Fatalf("%v %v", r, err)
			}
		}
	}
	if _, err = signedRelease(data, sig, "stable", "linux", "amd64"); err == nil {
		t.Fatal("crossed channels")
	}
	if _, err = signedRelease(append(data, ' '), sig, "alpha", "linux", "amd64"); err == nil {
		t.Fatal("accepted changed manifest")
	}
	if releaseChannel("1.2.3") != "stable" || releaseChannel("dev") != "" || releaseChannel("1.0.0-alpha.09") != "" {
		t.Fatal("wrong channel")
	}
}
func TestUpdatePolicy(t *testing.T) {
	for _, path := range []string{"/opt/zockrad/zockrad", "/usr/bin/zockrad", "/nix/store/test/bin/zockrad"} {
		if _, ok := installMethod(path, "linux", "direct"); ok {
			t.Fatal(path)
		}
	}
	if _, ok := installMethod("/home/me/zockrad", "linux", "source"); ok {
		t.Fatal("development")
	}
	if _, ok := installMethod("/home/me/zockrad", "linux", "direct"); !ok {
		t.Fatal("portable")
	}
	if _, ok := installMethod("/Volumes/Zockrad/Zockrad.app/Contents/MacOS/zockrad", "darwin", "direct"); ok {
		t.Fatal("disk image")
	}
	a := App{host: &Host{E: Event{Phase: "match"}}, client: &Client{}}
	if _, busy := a.updateActivity(); !busy {
		t.Fatal("live round")
	}
	a.host.E.Phase = "lobby"
	if _, busy := a.updateActivity(); busy {
		t.Fatal("idle")
	}
	a.client.running = map[string]bool{"player": true}
	if _, busy := a.updateActivity(); !busy {
		t.Fatal("active player")
	}
}
func TestUpdateInstall(t *testing.T) {
	for _, system := range []string{"windows", "linux", "darwin"} {
		targets, required := updateLayout(system)
		var buf bytes.Buffer
		zw := zip.NewWriter(&buf)
		for _, file := range append(required, "private.txt") {
			w, err := zw.Create(file)
			if err != nil {
				t.Fatal(err)
			}
			fmt.Fprint(w, "new")
		}
		if err := zw.Close(); err != nil {
			t.Fatal(err)
		}
		root := t.TempDir()
		stage := t.TempDir()
		path := filepath.Join(root, "test.zip")
		if err := os.WriteFile(path, buf.Bytes(), 0600); err != nil {
			t.Fatal(err)
		}
		r := releaseFile{Digest: fmt.Sprintf("%x", sha256.Sum256(buf.Bytes()))}
		if err := r.unpack(path, stage, system); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(filepath.Join(stage, "private.txt")); !os.IsNotExist(err) {
			t.Fatal("unrelated file")
		}
		if err := os.WriteFile(path, []byte("broken"), 0600); err != nil {
			t.Fatal(err)
		}
		if err := r.unpack(path, t.TempDir(), system); err == nil {
			t.Fatal("accepted changed download")
		}
		for _, file := range targets {
			if err := os.WriteFile(filepath.Join(root, file), []byte("old"), 0600); err != nil {
				t.Fatal(err)
			}
		}
		fail := errors.New("failed to start")
		if err := swapRuntime(root, stage, targets, func() error { return fail }); !errors.Is(err, fail) {
			t.Fatal(err)
		}
		for _, file := range targets {
			if b, _ := os.ReadFile(filepath.Join(root, file)); string(b) != "old" {
				t.Fatal("rollback failed")
			}
		}
		if err := swapRuntime(root, stage, targets, func() error { return nil }); err != nil {
			t.Fatal(err)
		}
	}
}
