package main

import (
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"
)

// Only release runtime files belong to the updater. Portable folders may
// contain unrelated files, including the user's event and game library.
func updateLayout(system string) (targets, required []string) {
	switch system {
	case "darwin":
		return []string{"Zockrad.app"}, []string{"Zockrad.app/Contents/MacOS/zockrad", "Zockrad.app/Contents/MacOS/zockrad-lan", "Zockrad.app/Contents/Info.plist"}
	case "windows":
		targets = []string{"wintun.dll", "zockrad-lan.exe", "zockrad.exe"}
		if runtime.GOARCH == "amd64" {
			targets = append(targets, "WinDivert64.sys")
		}
	default:
		targets = []string{"zockrad-lan", "zockrad"}
	}
	return targets, targets
}

func (r releaseFile) unpack(path, dir, system string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	if err = r.verify(f); err != nil {
		return err
	}
	size, err := f.Seek(0, io.SeekEnd)
	if err != nil {
		return err
	}
	z, err := zip.NewReader(f, size)
	if err != nil {
		return err
	}
	_, required := updateLayout(system)
	remaining := int64(512 << 20)
	for _, entry := range z.File {
		name := entry.Name
		if entry.FileInfo().IsDir() {
			continue
		}
		if !fs.ValidPath(name) || strings.Contains(name, "\\") || !filepath.IsLocal(filepath.FromSlash(name)) || !entry.Mode().IsRegular() {
			return errors.New("Ungültiger Update-Pfad")
		}
		if !slices.Contains(required, name) && !(system == "darwin" && strings.HasPrefix(name, "Zockrad.app/Contents/")) {
			continue
		}
		dest := filepath.Join(dir, filepath.FromSlash(name))
		if err = os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
			return err
		}
		mode := os.FileMode(0644)
		if slices.Contains(required[:2], name) || system != "darwin" {
			mode = 0755
		}
		src, err := entry.Open()
		if err != nil {
			return err
		}
		out, err := os.OpenFile(dest, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
		if err != nil {
			src.Close()
			return err
		}
		n, err := io.Copy(out, io.LimitReader(src, remaining+1))
		err = errors.Join(err, src.Close(), out.Close())
		if err != nil {
			return err
		}
		remaining -= n
		if remaining < 0 {
			return errors.New("Entpacktes Update zu groß")
		}
	}
	for _, name := range required {
		st, err := os.Stat(filepath.Join(dir, name))
		if err != nil || !st.Mode().IsRegular() || st.Size() == 0 {
			return fmt.Errorf("Update unvollständig: %s", name)
		}
	}
	return nil
}

// Keep backups on the destination volume until the new process starts.
func swapRuntime(root, stage string, targets []string, start func() error) (err error) {
	var undo []func() error
	defer func() {
		if err != nil {
			for i := len(undo) - 1; i >= 0; i-- {
				err = errors.Join(err, undo[i]())
			}
		}
	}()
	for _, name := range targets {
		dst, src, old := filepath.Join(root, name), filepath.Join(stage, name), filepath.Join(stage, "old-"+name)
		if err = os.Rename(dst, old); err != nil {
			return err
		}
		undo = append(undo, func() error { return os.Rename(old, dst) })
		if err = os.Rename(src, dst); err != nil {
			return err
		}
		undo = append(undo, func() error { return os.Rename(dst, src) })
	}
	return start()
}

// The child waits for EOF so the controller port and Syncthing database
// are released by normal shutdown before the new client opens them.
var restartPipe *os.File

func awaitPreviousProcess() {
	stage := os.Getenv("ZOCKRAD_RESTART_STAGE")
	if stage == "" {
		return
	}
	os.Unsetenv("ZOCKRAD_RESTART_STAGE")
	_, _ = io.Copy(io.Discard, os.Stdin)
	time.Sleep(200 * time.Millisecond)
	if runtime.GOOS == "windows" && filepath.Base(stage) == stage && strings.HasPrefix(stage, ".zockrad-update-") {
		if exe, err := os.Executable(); err == nil {
			dir := filepath.Join(filepath.Dir(exe), stage)
			os.Remove(filepath.Join(dir, "old-zockrad.exe"))
			os.Remove(dir)
		}
	}
}
func restartClient(exe, stage string, host bool) error {
	reader, writer, err := os.Pipe()
	if err != nil {
		return err
	}
	defer reader.Close()
	args := os.Args[1:]
	if host {
		args = append(args, "-controller")
	}
	cmd := exec.Command(exe, args...)
	cmd.Stdin = reader
	cmd.Env = append(os.Environ(), "ZOCKRAD_RESTART_STAGE="+filepath.Base(stage))
	if err = cmd.Start(); err != nil {
		writer.Close()
		return err
	}
	restartPipe = writer
	return nil
}

func installRelease(r releaseFile, path, exe string, original os.FileInfo, host bool) error {
	root := filepath.Dir(exe)
	if runtime.GOOS == "darwin" {
		root = filepath.Clean(filepath.Join(root, "../../.."))
	}
	stage, err := os.MkdirTemp(root, ".zockrad-update-")
	if err != nil {
		return err
	}
	targets, _ := updateLayout(runtime.GOOS)
	defer func() {
		// Preserve recovery files if rollback itself failed.
		if restartPipe == nil {
			for _, name := range targets {
				if _, err := os.Lstat(filepath.Join(stage, "old-"+name)); !os.IsNotExist(err) {
					return
				}
			}
		}
		os.RemoveAll(stage)
	}()
	if err = r.unpack(path, stage, runtime.GOOS); err != nil {
		return err
	}
	current, err := os.Stat(exe)
	if err != nil || !os.SameFile(original, current) {
		return errors.New("Installation hat sich geändert. Bitte neu starten.")
	}
	return swapRuntime(root, stage, targets, func() error {
		if err := refreshLANService(r, root); err != nil {
			return fmt.Errorf("LAN-Dienst aktualisieren: %w", err)
		}
		return restartClient(exe, stage, host)
	})
}
