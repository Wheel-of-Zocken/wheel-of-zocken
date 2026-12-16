package main

import (
	"context"
	"errors"

	webview "github.com/jchv/go-webview2"
	"github.com/jchv/go-webview2/webviewloader"
)

func desktopWindow(ctx context.Context, title, address string) error {
	if v, err := webviewloader.GetInstalledVersion(); err != nil || v == "" {
		return errors.New("WebView2 fehlt")
	}
	w := webview.NewWithOptions(webview.WebViewOptions{AutoFocus: true, WindowOptions: webview.WindowOptions{IconId: 1, Title: title, Width: 1220, Height: 800, Center: true}})
	if w == nil {
		return errors.New("WebView2 fehlt")
	}
	if address != stageURL {
		defer windowsTray(ctx, w)()
	}
	w.Navigate(address)
	stop := context.AfterFunc(ctx, w.Destroy)
	defer stop()
	w.Run()
	return nil
}
