package main

import (
	"context"
	_ "embed"
	"sync/atomic"

	"fyne.io/systray"
	webview "github.com/jchv/go-webview2"
	"golang.org/x/sys/windows"
)

//go:embed scripts/mark.ico
var trayICO []byte

// WebView2 already pumps the thread's Windows messages, including those for
// the notification icon. Subclass only our top-level window.
func windowsTray(ctx context.Context, w webview.WebView) func() {
	hwnd := uintptr(w.Window())
	controls := windows.NewLazySystemDLL("comctl32.dll")
	subclass := controls.NewProc("SetWindowSubclass")
	next := controls.NewProc("DefSubclassProc")
	user := windows.NewLazySystemDLL("user32.dll")
	show := user.NewProc("ShowWindow")
	foreground := user.NewProc("SetForegroundWindow")
	iconic := user.NewProc("IsIconic")
	var ready atomic.Bool
	ctx, cancel := context.WithCancel(ctx)
	callback := windows.NewCallback(func(hwnd, msg, wp, lp, id, data uintptr) uintptr {
		const wmClose = 0x10
		if msg == wmClose && ready.Load() && ctx.Err() == nil {
			show.Call(hwnd, 0) // SW_HIDE
			return 0
		}
		result, _, _ := next.Call(hwnd, msg, wp, lp)
		return result
	})
	if ok, _, _ := subclass.Call(hwnd, callback, 1, 0); ok == 0 {
		return cancel
	}
	restore := func() {
		w.Dispatch(func() {
			mode := uintptr(5) // SW_SHOW, preserving maximized state
			if minimized, _, _ := iconic.Call(hwnd); minimized != 0 {
				mode = 9
			} // SW_RESTORE
			show.Call(hwnd, mode)
			foreground.Call(hwnd)
		})
	}
	systray.Register(func() {
		trayMenu(ctx, trayICO, restore, func() { cancel(); w.Destroy() })
		ready.Store(true)
	}, nil)
	return func() {
		cancel()
		systray.Quit()
	}
}
