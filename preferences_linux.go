package main

import (
	"context"
	"errors"
	"sync/atomic"

	"github.com/godbus/dbus/v5"
)

func notifyDesktop(ctx context.Context, title string) error {
	conn, err := dbus.SessionBus()
	if err != nil {
		return err
	}
	return conn.Object("org.freedesktop.Notifications", "/org/freedesktop/Notifications").CallWithContext(ctx, "org.freedesktop.Notifications.Notify", 0, windowTitle, uint32(0), "zockrad", windowTitle, title, []string{}, map[string]dbus.Variant{}, int32(5000)).Err
}

type dialogRequest struct {
	folder bool
	result chan string
}

var chooserReady atomic.Bool
var chooser = make(chan dialogRequest)

func pickPath(ctx context.Context, folder bool) (string, error) {
	if !chooserReady.Load() {
		return "", errors.New(trayText("GTK-Dateiauswahl fehlt. Pfad manuell eingeben.", "GTK file chooser unavailable. Enter the path manually."))
	}
	r := dialogRequest{folder, make(chan string, 1)}
	select {
	case chooser <- r:
	case <-ctx.Done():
		return "", ctx.Err()
	}
	select {
	case p := <-r.result:
		return p, nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}
