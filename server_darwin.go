package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"
)

func configureServer(cmd *exec.Cmd) { cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true} }
func killServer(cmd *exec.Cmd) {
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	_, entry := runtimeFiles("mac-wine")
	server := filepath.Join(cmd.Dir, ".woz-runtime", "runtime", filepath.Dir(entry), "wineserver")
	stop := exec.CommandContext(ctx, server, "-k")
	stop.Env = append(os.Environ(), "WINEPREFIX="+filepath.Join(cmd.Dir, ".wine"))
	_ = stop.Run()
	_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
}
