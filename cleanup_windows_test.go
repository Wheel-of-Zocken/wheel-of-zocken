package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

func TestRemoveSyncedTreeWaitsForHandle(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "receiveonly")
	must(t, os.Mkdir(dir, 0700))
	name, err := windows.UTF16PtrFromString(dir)
	must(t, err)
	handle, err := windows.CreateFile(name, windows.GENERIC_READ, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, nil, windows.OPEN_EXISTING, windows.FILE_FLAG_BACKUP_SEMANTICS, 0)
	must(t, err)
	if err := os.RemoveAll(dir); !errors.Is(err, windows.ERROR_SHARING_VIOLATION) {
		windows.CloseHandle(handle)
		t.Fatalf("expected a Windows sharing violation, got %v", err)
	}
	closed := make(chan error, 1)
	time.AfterFunc(100*time.Millisecond, func() { closed <- windows.CloseHandle(handle) })
	err = removeSyncedTree(dir)
	must(t, <-closed)
	must(t, err)
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatal("old share still exists")
	}
}
