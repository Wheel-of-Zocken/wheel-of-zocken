package main

import "os/exec"

func configureServer(cmd *exec.Cmd) {}
func killServer(cmd *exec.Cmd)      { _ = cmd.Process.Kill() }
