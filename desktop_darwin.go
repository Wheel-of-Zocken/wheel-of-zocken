//go:build cgo

package main

import (
	"context"
	"errors"

	webview "github.com/webview/webview_go"
)

func desktopWindow(ctx context.Context, title, address string) error {
	w := webview.New(false)
	if w == nil {
		return errors.New("WebKit nicht verfügbar")
	}
	defer w.Destroy()
	w.SetTitle(title)
	w.SetSize(1220, 800, webview.HintNone)
	w.Navigate(address)
	stop := context.AfterFunc(ctx, w.Terminate)
	defer stop()
	w.Run()
	return nil
}
