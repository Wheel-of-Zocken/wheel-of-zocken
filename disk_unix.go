//go:build linux || darwin

package main

import "golang.org/x/sys/unix"

func diskFree(path string) int64 {
	var s unix.Statfs_t
	if unix.Statfs(path, &s) != nil {
		return -1
	}
	return int64(s.Bavail) * int64(s.Bsize)
}
