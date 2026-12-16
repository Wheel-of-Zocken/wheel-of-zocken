package main

import "golang.org/x/sys/windows"

func diskFree(path string) int64 {
	p, e := windows.UTF16PtrFromString(path)
	var free uint64
	if e != nil || windows.GetDiskFreeSpaceEx(p, &free, nil, nil) != nil {
		return -1
	}
	return int64(free)
}
