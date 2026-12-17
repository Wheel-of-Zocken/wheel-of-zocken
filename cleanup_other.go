//go:build !windows

package main

import "os"

func removeSyncedTree(path string) error { return os.RemoveAll(path) }
