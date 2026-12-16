package main

import (
	"context"
	_ "embed"
	"strings"
	"sync/atomic"
	"time"

	"fyne.io/systray"
	"github.com/godbus/dbus/v5"
)

//go:embed scripts/tray.png
var trayPNG []byte

// Do not hide a window that cannot be retrieved. A session bus alone is
// insufficient: the desktop may have no tray host, or the panel may restart.
func trayVisible(ctx context.Context, bus *dbus.Conn) bool {
	const watcher = "org.kde.StatusNotifierWatcher"
	var props map[string]dbus.Variant
	probe, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	err := bus.Object(watcher, "/StatusNotifierWatcher").CallWithContext(probe, "org.freedesktop.DBus.Properties.GetAll", 0, watcher).Store(&props)
	if err != nil || props["IsStatusNotifierHostRegistered"].Value() != true {
		return false
	}
	items, _ := props["RegisteredStatusNotifierItems"].Value().([]string)
	for _, item := range items {
		name, _, _ := strings.Cut(item, "/")
		for _, ours := range bus.Names() {
			if name == ours {
				return true
			}
		}
	}
	return false
}

func linuxTray(ctx context.Context, hidden *atomic.Bool, show, exit func()) (func() bool, func()) {
	bus, err := dbus.SessionBus()
	if err != nil {
		return func() bool { return false }, func() {}
	}
	ctx, cancel := context.WithCancel(ctx)
	start, end := systray.RunWithExternalLoop(nil, nil)
	trayMenu(ctx, trayPNG, show, exit)
	start()
	go func() {
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
			if hidden.Load() && !trayVisible(ctx, bus) && ctx.Err() == nil {
				show()
			}
		}
	}()
	return func() bool { return trayVisible(ctx, bus) }, func() { cancel(); end() }
}
