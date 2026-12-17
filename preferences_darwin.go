package main

import (
	"context"
	"os/exec"
	"strings"
)

func pickPath(ctx context.Context, folder bool) (string, error) {
	kind := "file"
	if folder {
		kind = "folder"
	}
	b, e := exec.CommandContext(ctx, "/usr/bin/osascript", "-e", "try\nreturn POSIX path of (choose "+kind+")\non error number -128\nreturn \"\"\nend try").Output()
	return strings.TrimSuffix(string(b), "\n"), e
}
func notifyDesktop(ctx context.Context, title string) error {
	return exec.CommandContext(ctx, "/usr/bin/osascript", "-e", `display notification "`+title+`" with title "Zockrad"`).Run()
}
