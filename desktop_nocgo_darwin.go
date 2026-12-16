//go:build !cgo

package main

import (
	"context"
	"errors"
)

func desktopWindow(context.Context, string, string) error {
	return errors.New("macOS-Desktop benötigt einen Build mit CGO")
}
