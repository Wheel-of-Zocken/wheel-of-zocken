package main

import (
	"context"
	"errors"
	"golang.org/x/sys/windows"
	"unsafe"

	webview "github.com/jchv/go-webview2"
	"github.com/jchv/go-webview2/webviewloader"
)

func desktopWindow(ctx context.Context, title, address string) error {
	if v, err := webviewloader.GetInstalledVersion(); err != nil || v == "" {
		return errors.New("WebView2 fehlt")
	}
	b := windowBounds()
	w := webview.NewWithOptions(webview.WebViewOptions{AutoFocus: true, WindowOptions: webview.WindowOptions{IconId: 1, Title: title, Width: uint(b.Width), Height: uint(b.Height), Center: true}})
	if w == nil {
		return errors.New("WebView2 fehlt")
	}
	user := windows.NewLazySystemDLL("user32.dll")
	hwnd := uintptr(w.Window())
	if address == stageURL {
		user.NewProc("SetWindowLongW").Call(hwnd, ^uintptr(15), 0x90000000)
		user.NewProc("ShowWindow").Call(hwnd, 3)
	} else {
		if b.X != 0 || b.Y != 0 {
			rect := [4]int32{b.X, b.Y, b.X + b.Width, b.Y + b.Height}
			if monitor, _, _ := user.NewProc("MonitorFromRect").Call(uintptr(unsafe.Pointer(&rect)), 0); monitor != 0 {
				user.NewProc("SetWindowPos").Call(hwnd, 0, uintptr(b.X), uintptr(b.Y), 0, 0, 5)
			}
		}

		defer windowsTray(ctx, w)()
	}
	w.Navigate(address)
	stop := context.AfterFunc(ctx, w.Destroy)
	defer stop()
	w.Run()
	return nil
}
