package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"syscall"
	"time"
)

// Proton starts wineserver and child processes in their own sessions. A process group
// alone only stops the wrapper. Tag each launch separately so simultaneous
// games and other Proton prefixes on the controller stay untouched.
func configureServer(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Env = append(cmd.Environ(), "WOZ_SERVER_SESSION="+token())
}
func killServer(cmd *exec.Cmd) {
	tag := []byte(cmd.Env[len(cmd.Env)-1] + "\x00")
	_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	for range 20 {
		entries, _ := os.ReadDir("/proc")
		found := false
		for _, entry := range entries {
			pid, err := strconv.Atoi(entry.Name())
			if err != nil || pid <= 1 {
				continue
			}
			dir := filepath.Join("/proc", entry.Name())
			st, err := os.Stat(dir)
			if err != nil || st.Sys().(*syscall.Stat_t).Uid != uint32(os.Geteuid()) {
				continue
			}
			// Acquire a process handle before checking membership to avoid PID reuse.
			proc, err := os.FindProcess(pid)
			if err != nil {
				continue
			}
			env, err := os.ReadFile(filepath.Join(dir, "environ"))
			if err == nil && (bytes.HasPrefix(env, tag) || bytes.Contains(env, append([]byte{0}, tag...))) {
				found = true
				_ = proc.Kill()
			}
			_ = proc.Release()
		}
		if !found {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
}
