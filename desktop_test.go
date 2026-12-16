package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDesktopRoutes(t *testing.T) {
	a := &App{desktop: context.Background()}
	h := guard(a.local(), "127.0.0.1:8080")
	post := func(path, body string) int {
		r := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:8080"+path, strings.NewReader(body))
		r.Header.Set("Origin", "http://127.0.0.1:8080")
		r.Header.Set("X-WOZ", "1")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}
	if post("/projector", "{}") != 403 {
		t.Fatal("player opened a projector")
	}
	a.host = &Host{}
	a.projector.running = true
	if post("/projector", "{}") < 400 {
		t.Fatal("duplicate projector accepted")
	}
	for _, link := range []string{"file:///app", "javascript:void(0)", "https://user@example.com", "https:///path"} {
		if post("/external", `{"URL":"`+link+`"}`) < 400 {
			t.Errorf("accepted %q", link)
		}
	}
	a.desktop = nil
	if post("/projector", "{}") != 403 {
		t.Fatal("headless projector accepted")
	}
}
