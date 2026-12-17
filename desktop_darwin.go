//go:build cgo

package main

/*
#cgo LDFLAGS: -framework Cocoa
void *installTray(void *window);
void stageWindow(void *window);
void removeTray(void *tray);
*/
import "C"

import (
	"context"
	"errors"

	webview "github.com/webview/webview_go"
)

//export traySelection
func traySelection(index C.int) {
	if index == 1 {
		queueTray("downloads")
	} else {
		queueTray("settings")
	}
}

//export trayPercent
func trayPercent() C.int {
	p := trayProgress.Load()
	if p == nil {
		return -1
	}
	return C.int(*p)
}

//export trayEnglish
func trayEnglish() C.int {
	if englishTray.Load() {
		return 1
	}
	return 0
}

func desktopWindow(ctx context.Context, title, address string) error {
	w := webview.New(false)
	if w == nil {
		return errors.New("WebKit nicht verfügbar")
	}
	defer w.Destroy()
	w.SetTitle(title)
	w.SetSize(1220, 800, webview.HintNone)
	if address == stageURL {
		C.stageWindow(w.Window())
	} else {
		tray := C.installTray(w.Window())
		defer C.removeTray(tray)
	}
	w.Navigate(address)
	stop := context.AfterFunc(ctx, w.Terminate)
	defer stop()
	w.Run()
	return nil
}
