package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func (c *Client) gamesDir() string {
	if c.library.Games != "" {
		return c.library.Games
	}
	return filepath.Join(c.cache, "games")
}
func (c *Client) blocksDir() string {
	if c.library.Downloads != "" {
		return filepath.Join(c.library.Downloads, "blocks")
	}
	return filepath.Join(c.cache, "blocks")
}
func (p *preshare) shareRoot() string {
	if p.downloads != "" {
		return p.downloads
	}
	return p.root
}

type folderInfo struct {
	Path, Parent string
	Folders      []string
	Free         int64
}

func browse(path string) (folderInfo, error) {
	if path == "" {
		path, _ = os.UserHomeDir()
	}
	if !filepath.IsAbs(path) {
		return folderInfo{}, errors.New("Bitte einen absoluten Pfad angeben")
	}
	path, err := filepath.EvalSymlinks(path)
	if err != nil {
		return folderInfo{}, err
	}
	entries, err := os.ReadDir(path)
	if err != nil {
		return folderInfo{}, err
	}
	out := folderInfo{Path: path, Parent: filepath.Dir(path), Free: diskFree(path)}
	for _, entry := range entries {
		if entry.IsDir() && !strings.HasPrefix(entry.Name(), ".") {
			out.Folders = append(out.Folders, filepath.Join(path, entry.Name()))
		}
	}
	return out, nil
}

type tree struct{ src, rel string }

func (c *Client) trees(kind string) ([]tree, error) {
	var roots []tree
	switch kind {
	case "games":
		roots = []tree{{c.gamesDir(), ""}}
	case "downloads":
		roots = []tree{{c.blocksDir(), "blocks"}}
		for _, mode := range []string{"receiveonly", "sendonly"} {
			roots = append(roots, tree{filepath.Join(c.internet.shareRoot(), mode), mode})
		}
	default:
		return nil, errors.New("Unbekannter Speicherbereich")
	}
	// Ignore unrelated files in older cache directories.
	var result []tree
	for _, root := range roots {
		entries, err := os.ReadDir(root.src)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		for _, entry := range entries {
			if !validID(entry.Name()) {
				continue
			}
			if entry.Type()&os.ModeSymlink != 0 || entry.IsDir() != (root.rel != "blocks") {
				return nil, errors.New("Ungültiger Bibliothekseintrag: " + entry.Name())
			}
			result = append(result, tree{filepath.Join(root.src, entry.Name()), filepath.Join(root.rel, entry.Name())})
		}
	}
	return result, nil
}
func inside(parent, path string) bool {
	rel, err := filepath.Rel(parent, path)
	return err == nil && filepath.IsLocal(rel)
}
func treeSize(trees []tree, cache bool) (int64, error) {
	blocks := map[string]fs.FileInfo{}
	var total int64
	for _, t := range trees {
		err := filepath.WalkDir(t.src, func(path string, d fs.DirEntry, err error) error {
			if err != nil || !d.Type().IsRegular() {
				return err
			}
			info, err := d.Info()
			if err == nil {
				if cache && validID(d.Name()) {
					if src := blocks[d.Name()]; src != nil && os.SameFile(info, src) {
						return nil
					}
					if t.rel == filepath.Join("blocks", d.Name()) {
						blocks[d.Name()] = info
					}
				}
				total += info.Size()
			}
			return err
		})
		if err != nil {
			return 0, err
		}
	}
	return total, nil
}

func copyChecked(src, dst string, info fs.FileInfo) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0600|info.Mode().Perm()&0111)
	if err != nil {
		return err
	}
	defer out.Close()
	a, b := sha256.New(), sha256.New()
	if _, err = io.Copy(io.MultiWriter(out, a), in); err != nil {
		return err
	}
	if err = out.Sync(); err != nil {
		return err
	}
	if _, err = out.Seek(0, 0); err != nil {
		return err
	}
	if _, err = io.Copy(b, out); err != nil {
		return err
	}
	if !bytes.Equal(a.Sum(nil), b.Sum(nil)) {
		return errors.New("Kopierfehler: " + src)
	}
	if err = out.Close(); err != nil {
		return err
	}
	return os.Chtimes(dst, info.ModTime(), info.ModTime())
}

func (c *Client) copyTrees(trees []tree, dest string, cache bool, total int64) error {
	var copied int64
	// Syncthing shares and blocks normally point to the same file.
	links := map[string]string{}
	for _, t := range trees {
		err := filepath.WalkDir(t.src, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			rel, err := filepath.Rel(t.src, path)
			if err != nil {
				return err
			}
			dst := filepath.Join(dest, t.rel, rel)
			if d.IsDir() {
				return os.MkdirAll(dst, 0700)
			}
			if err = os.MkdirAll(filepath.Dir(dst), 0700); err != nil {
				return err
			}
			if !cache && d.Type()&os.ModeSymlink != 0 {
				// Proton prefixes contain links. Never traverse them.
				target, err := os.Readlink(path)
				if err != nil {
					return err
				}
				return os.Symlink(target, dst)
			}
			info, err := d.Info()
			if err != nil {
				return err
			}
			if !info.Mode().IsRegular() {
				return errors.New("Sonderdatei kann nicht verschoben werden: " + path)
			}
			if cache && validID(d.Name()) {
				if old := links[d.Name()]; old != "" {
					st, err := os.Stat(old)
					if err == nil && os.SameFile(info, st) && os.Link(filepath.Join(dest, "blocks", d.Name()), dst) == nil {
						return nil
					}
				} else if t.rel == filepath.Join("blocks", d.Name()) {
					links[d.Name()] = path
				}
			}
			if err := copyChecked(path, dst, info); err != nil {
				return err
			}
			copied += info.Size()
			c.operation.Store(&operationProgress{"Kopiert und geprüft", copied, total, true})
			if c.cancelled.Load() {
				return errors.New("Abgebrochen")
			}
			return nil
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// Move into a new app-owned subfolder. Never merge into or delete a user-selected directory.
func (c *Client) move(kind, parent string) (err error) {
	if len(c.running) > 0 {
		return errors.New("Bitte laufende Spiele zuerst beenden")
	}
	folder, err := browse(parent)
	if err != nil {
		return err
	}
	name := map[string]string{"games": "Zockrad-Spiele", "downloads": "Zockrad-Downloads"}[kind]
	if name == "" {
		return errors.New("Unbekannter Speicherbereich")
	}
	dest := filepath.Join(folder.Path, name)
	p := c.internet
	for _, base := range []string{c.cache, c.gamesDir(), c.library.Downloads} {
		if base == "" {
			continue
		}
		if resolved, e := filepath.EvalSymlinks(base); e == nil {
			base = resolved
		}
		if inside(base, dest) || inside(dest, base) {
			return errors.New("Speicherorte dürfen sich nicht überschneiden")
		}
	}
	if _, e := os.Lstat(dest); !os.IsNotExist(e) {
		return fmt.Errorf("Ziel bereits vorhanden: %s", dest)
	}
	if kind == "downloads" {
		p.mu.Lock()
		defer p.mu.Unlock()
		p.stopLocked()
		defer func() {
			if e := p.apply(); e != nil {
				err = errors.Join(err, fmt.Errorf("Synchronisierung: %w", e))
			}
		}()
	}
	trees, err := c.trees(kind)
	if err != nil {
		return err
	}
	size, err := treeSize(trees, kind == "downloads")
	if err != nil {
		return err
	}
	if folder.Free >= 0 && size > folder.Free {
		return errors.New("Zu wenig Speicherplatz am Ziel")
	}
	tmp, err := os.MkdirTemp(folder.Path, ".woz-move-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	if err = c.copyTrees(trees, tmp, kind == "downloads", size); err != nil {
		return err
	}
	if kind == "downloads" {
		if err = os.MkdirAll(filepath.Join(tmp, "blocks"), 0700); err != nil {
			return err
		}
	}
	if err = os.Rename(tmp, dest); err != nil {
		return err
	}
	oldGames, oldDownloads := c.library.Games, c.library.Downloads
	next := c.library
	if kind == "games" {
		next.Games = dest
	} else {
		next.Downloads = dest
	}
	if err = c.saveLibrary(next); err != nil {
		_ = os.RemoveAll(dest)
		return err
	}
	if kind == "downloads" {
		p.downloads = next.Downloads
	}
	c.catalogRevision = ""
	c.verified = map[string]bool{}
	remove := os.RemoveAll
	if kind == "downloads" {
		remove = removeSyncedTree
	}
	for _, t := range trees {
		if e := remove(t.src); e != nil {
			err = errors.Join(err, fmt.Errorf("Verschoben, alte Kopie bleibt: %w", e))
		}
	}
	// Remove empty app folders only. Never remove unrelated files.
	if kind == "games" && oldGames != "" {
		_ = os.Remove(oldGames)
	}
	if kind == "downloads" && oldDownloads != "" {
		for _, part := range []string{"blocks", "sendonly", "receiveonly"} {
			_ = os.Remove(filepath.Join(oldDownloads, part))
		}
		_ = os.Remove(oldDownloads)
	}
	return err
}
