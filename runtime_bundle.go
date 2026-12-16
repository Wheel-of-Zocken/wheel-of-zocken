package main

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// Only the controller contacts the upstreams. The pinned digests also
// prevent arbitrary archives supplied in an event from reaching system tar.
type component struct{ file, url, sum string }

var protonParts = []component{
	{"ge.tar.gz", "https://github.com/GloriousEggroll/proton-ge-custom/releases/download/GE-Proton11-19/GE-Proton11-19-x86_64.tar.gz", "84f8a906b3bf0597489050ddc709f205ba13668debeb412e26c921675b877f9f"},
	{"python.tar.gz", "https://github.com/astral-sh/python-build-standalone/releases/download/20261215/cpython-3.12.16%2B20261215-x86_64-unknown-linux-gnu-install_only_stripped.tar.gz", "482ab7e324d42b0701f9ae88a8a86e9591b84a9a89d69e91d760796474609aad"},
}
var macParts = []component{
	{"mac.tar.xz", "https://github.com/Gcenx/macOS_Wine_builds/releases/download/11.0_1/wine-stable-11.0_1-macos-x64.tar.xz", "b50dc50ec7f41d58b115a6b685d4d1315ba3c797bd3aa0f49213f2703cb82388"},
}
var propParts = []component{
	{"mmsource-1.12.0-git1231-windows.zip", "https://mms.alliedmods.net/mmsdrop/1.12/mmsource-1.12.0-git1231-windows.zip", "9ea0df1022e49af680a0abfd037f91ffc331f6bda113e161d2c460e3a76fce32"},
	{"sourcemod-1.12.0-git7265-windows.zip", "https://sm.alliedmods.net/smdrop/1.12/sourcemod-1.12.0-git7265-windows.zip", "63dbf5da2557c10b3986791fd29e5b95e9282777837769ef29378bb0e1fc7784"},
	{"css_hide_and_seek_1.6.0.zip", "https://github.com/blackdevil72/SM-Hide-and-Seek/releases/download/1.6.0/css_hide_and_seek_1.6.0.zip", "aead97053860e4c76266997555108fde2f732b08983a8e41f73ec3052311f1b0"},
}

func (c component) verify(path string) error {
	f, e := os.Open(path)
	if e != nil {
		return e
	}
	defer f.Close()
	h := sha256.New()
	if _, e = io.Copy(h, f); e != nil {
		return e
	}
	if fmt.Sprintf("%x", h.Sum(nil)) != c.sum {
		return fmt.Errorf("Falsche Prüfsumme: %s", c.file)
	}
	return nil
}
func (c component) download() (string, error) {
	cache, e := os.UserCacheDir()
	if e != nil {
		return "", e
	}
	file := filepath.Join(cache, "wheel-of-zocken", "components", c.sum, c.file)
	if c.verify(file) == nil {
		return file, nil
	}
	client := http.Client{Timeout: 30 * time.Minute}
	r, e := client.Get(c.url)
	if e != nil {
		return "", e
	}
	defer r.Body.Close()
	if r.StatusCode != http.StatusOK {
		return "", fmt.Errorf("%s: %s", c.file, r.Status)
	}
	e = atomicFile(file, func(f *os.File) error {
		h := sha256.New()
		if _, err := io.Copy(io.MultiWriter(f, h), io.LimitReader(r.Body, 1<<30)); err != nil {
			return err
		}
		if fmt.Sprintf("%x", h.Sum(nil)) != c.sum {
			return fmt.Errorf("Falsche Prüfsumme: %s", c.file)
		}
		return nil
	})
	return file, e
}

func runtimeLayer(parts []component, storage string) (Package, error) {
	dir, e := os.MkdirTemp("", "woz-runtime-*")
	if e != nil {
		return Package{}, e
	}
	defer os.RemoveAll(dir)
	dest := filepath.Join(dir, ".woz-runtime")
	if e = os.Mkdir(dest, 0700); e != nil {
		return Package{}, e
	}
	for _, part := range parts {
		src, e := part.download()
		if e != nil {
			return Package{}, e
		}
		file := filepath.Join(dest, part.file)
		if os.Link(src, file) != nil {
			e = atomicFile(file, func(out *os.File) error {
				f, err := os.Open(src)
				if err != nil {
					return err
				}
				defer f.Close()
				_, err = io.Copy(out, f)
				return err
			})
			if e != nil {
				return Package{}, e
			}
		}
	}
	return pack(os.DirFS(dir), "", storage)
}

func runtimeFiles(runner string) ([]component, string) {
	switch runner {
	case "proton":
		return protonParts, "GE-Proton11-19-x86_64/proton"
	case "mac-wine":
		return macParts, "Wine Stable.app/Contents/Resources/wine/bin/wine"
	}
	return nil, ""
}
func expandRuntime(dir, runner string) error {
	parts, entry := runtimeFiles(runner)
	if parts == nil {
		return nil
	}
	base := filepath.Join(dir, ".woz-runtime")
	if st, e := os.Lstat(base); e != nil || !st.IsDir() {
		return errors.New("Laufzeitarchiv fehlt")
	}
	if runtime.GOOS == "windows" {
		return errors.New("Falsches Laufzeitpaket")
	}
	temp, e := os.MkdirTemp(base, ".extract-*")
	if e != nil {
		return e
	}
	defer os.RemoveAll(temp)
	for _, part := range parts {
		file := filepath.Join(base, part.file)
		if e = part.verify(file); e != nil {
			return e
		}
		if out, err := exec.Command("tar", "-xf", file, "-C", temp).CombinedOutput(); err != nil {
			return fmt.Errorf("Laufzeit entpacken: %w %.250s", err, out)
		}
	}
	if _, e = os.Stat(filepath.Join(temp, entry)); e != nil {
		return e
	}
	final := filepath.Join(base, "runtime")
	if _, e = os.Lstat(final); os.IsNotExist(e) {
		return os.Rename(temp, final)
	}
	old, err := os.MkdirTemp(base, ".old-*")
	if err != nil {
		return err
	}
	prev := filepath.Join(old, "runtime")
	if err = os.Rename(final, prev); err != nil {
		return err
	}
	if err = os.Rename(temp, final); err != nil {
		_ = os.Rename(prev, final)
		return err
	}
	return os.RemoveAll(old)
}

func bundledCommand(dir, file, runner string) (*exec.Cmd, error) {
	root := filepath.Join(dir, ".woz-runtime", "runtime")
	_, entry := runtimeFiles(runner)
	exe := filepath.Join(root, entry)
	if _, err := os.Stat(exe); err != nil {
		return nil, errors.New("Laufzeit fehlt. Spieldateien reparieren.")
	}
	if runner == "mac-wine" && runtime.GOOS == "darwin" {
		cmd := exec.Command(exe, file)
		cmd.Dir = filepath.Dir(file)
		cmd.Env = append(os.Environ(), "WINEPREFIX="+filepath.Join(dir, ".wine"), "WINEDLLOVERRIDES=winemenubuilder.exe,mscoree,mshtml=")
		return cmd, nil
	}
	if runner != "proton" || runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		return nil, errors.New("Dieses Proton-Paket benötigt Linux x86-64")
	}
	prefix := filepath.Join(dir, ".proton")
	if err := os.MkdirAll(filepath.Join(prefix, "steam"), 0700); err != nil {
		return nil, err
	}
	python := filepath.Join(root, "python", "bin", "python3")
	args := []string{python, exe, "run", file}
	if _, err := os.Stat("/etc/NIXOS"); err == nil {
		if steamRun, err := exec.LookPath("steam-run"); err == nil {
			args = append([]string{steamRun}, args...)
		} else {
			// Resolve the FHS wrapper without installing anything into a profile.
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
			defer cancel()
			out, e := exec.CommandContext(ctx, "nix-build", "<nixpkgs>", "-A", "steam-run", "--no-out-link").Output()
			path := strings.TrimSpace(string(out))
			if e != nil || !strings.HasPrefix(path, "/nix/store/") || strings.Contains(path, "\n") {
				return nil, errors.New("NixOS konnte die FHS-Umgebung steam-run nicht bereitstellen. Netzwerk und nixpkgs prüfen.")
			}
			args = append([]string{filepath.Join(path, "bin", "steam-run")}, args...)
		}
	}
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Dir = filepath.Dir(file)
	cmd.Env = append(os.Environ(), "STEAM_COMPAT_DATA_PATH="+prefix, "STEAM_COMPAT_CLIENT_INSTALL_PATH="+filepath.Join(prefix, "steam"))
	return cmd, nil
}
