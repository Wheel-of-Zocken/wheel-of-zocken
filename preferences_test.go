package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDesktopPreferences(t *testing.T) {
	app := App{client: &Client{cache: t.TempDir()}}
	call := func(method, path, body string, want int) string {
		mux := http.NewServeMux()
		app.preferenceRoutes(mux)
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))
		if w.Code != want {
			t.Fatalf("%s: %d %q", path, w.Code, w.Body.String())
		}
		return w.Body.String()
	}
	call("POST", "/desktop", `{"Op":"folder"}`, 404)
	call("POST", "/preferences", `{"Language":"en","Seen":true,"Collapsed":true,"Library":true,"Notifications":true}`, 200)
	call("POST", "/preferences", `{"Language":"bogus"}`, 400)
	var p preferences
	must(t, json.Unmarshal([]byte(call("GET", "/preferences", "", 200)), &p))
	if p.Language != "en" || !p.Library || !p.Seen || !p.Collapsed || !p.Notifications {
		t.Fatalf("lost settings: %+v", p)
	}
	app.desktop = t.Context()
	call("POST", "/desktop", `{"Op":"notify","Phase":"arbitrary"}`, 400)
	call("POST", "/desktop", `{"Op":"unknown"}`, 400)
	queueTray("downloads")
	if takeTray() != "downloads" || takeTray() != "" {
		t.Fatal("tray action must be consumed once")
	}
}

func TestCancelActiveUpdate(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	u := updater{cancel: cancel}
	u.state.Enabled = true
	u.state.Busy = true
	must(t, u.action(&App{}, "cancel"))
	if ctx.Err() != context.Canceled {
		t.Fatal("update still running")
	}
}

func TestLibraryCancellationDuringProgress(t *testing.T) {
	c := &Client{}
	c.disk.Lock()
	defer c.disk.Unlock()
	c.operation.Store(&operationProgress{})
	c.handleLibrary(httptest.NewRecorder(), httptest.NewRequest("POST", "/library", strings.NewReader(`{"Op":"cancel"}`)))
	if !c.cancelled.Load() {
		t.Fatal("cancel must not wait on disk lock")
	}
}
