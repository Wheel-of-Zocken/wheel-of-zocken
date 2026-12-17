package main

import (
	"errors"
	"os"
	"runtime"
	"time"

	"golang.org/x/sys/windows"
)

// A stopped Syncthing scanner can briefly retain directory handles on Windows.
// Retry only sharing violations. Keep access errors and persistent locks visible.
func removeSyncedTree(path string) error {
	err := os.RemoveAll(path)
	if !errors.Is(err, windows.ERROR_SHARING_VIOLATION) {
		return err
	}
	runtime.GC() // Allow unreferenced directory handles to be closed by finalizers.
	for delay := 25 * time.Millisecond; delay <= 1600*time.Millisecond; delay *= 2 {
		time.Sleep(delay)
		err = os.RemoveAll(path)
		if !errors.Is(err, windows.ERROR_SHARING_VIOLATION) {
			break
		}
	}
	return err
}
