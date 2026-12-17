package main

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"
)

type checkResult struct {
	Checked, Damaged, Repaired int
	Files                      []string
}

func digest(r io.ReadCloser) ([]byte, error) {
	defer r.Close()
	h := sha256.New()
	_, err := io.Copy(h, r)
	return h.Sum(nil), err
}

// Compare against decrypted archive contents, not a mutable local checksum list.
func inspectFile(root *os.Root, f *zip.File, entry string, repair bool) (bool, error) {
	rel := filepath.FromSlash(f.Name)
	if !fs.ValidPath(f.Name) || !filepath.IsLocal(rel) || strings.Contains(f.Name, "\\") || !f.Mode().IsRegular() {
		return false, errors.New("Ungültiger Archivpfad")
	}
	src, err := f.Open()
	if err != nil {
		return false, err
	}
	expected, err := digest(src)
	if err != nil {
		return false, err
	}
	mode := 0600 | f.Mode().Perm()&0111
	if f.Name == entry {
		mode = 0700
	}
	if root == nil {
		return true, nil
	}
	st, err := root.Lstat(rel)
	if err == nil {
		if !st.Mode().IsRegular() {
			return false, fmt.Errorf("Keine reguläre Datei: %s", rel)
		}
		if uint64(st.Size()) == f.UncompressedSize64 && (runtime.GOOS == "windows" || st.Mode().Perm()&mode&0111 == mode&0111) {
			in, err := root.Open(rel)
			if err != nil {
				return false, err
			}
			actual, err := digest(in)
			if err != nil {
				return false, err
			}
			if bytes.Equal(expected, actual) {
				return false, nil
			}
		}
	} else if !os.IsNotExist(err) {
		return false, err
	}
	if !repair {
		return true, nil
	}
	if err = root.MkdirAll(filepath.Dir(rel), 0700); err != nil {
		return true, err
	}
	tmp := filepath.Join(filepath.Dir(rel), ".repair-"+token())
	out, err := root.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
	if err != nil {
		return true, err
	}
	defer root.Remove(tmp)
	src, err = f.Open()
	if err == nil {
		_, err = io.Copy(out, src)
		src.Close()
	}
	if err == nil {
		err = out.Sync()
	}
	closeErr := out.Close()
	if err != nil {
		return true, err
	}
	if closeErr != nil {
		return true, closeErr
	}
	in, err := root.Open(tmp)
	if err != nil {
		return true, err
	}
	actual, err := digest(in)
	if err != nil {
		return true, err
	}
	if !bytes.Equal(expected, actual) {
		return true, errors.New("Prüfsumme nach Reparatur falsch")
	}
	return true, root.Rename(tmp, rel)
}

func (c *Client) check(id string, p Package, repair bool) (checkResult, error) {
	var result checkResult
	if c.running[id] {
		return result, errors.New("Bitte das Spiel zuerst beenden")
	}
	dir := filepath.Join(c.gamesDir(), id)
	if repair {
		if err := os.MkdirAll(dir, 0700); err != nil {
			return result, err
		}
	}
	if info, err := os.Lstat(dir); err == nil && !info.IsDir() {
		return result, errors.New("Ungültiger Spielordner")
	}
	root, err := os.OpenRoot(dir)
	if err == nil {
		defer root.Close()
	} else if !os.IsNotExist(err) || repair {
		return result, err
	}
	for _, part := range layers(p) {
		if len(part.Chunks) == 0 {
			continue
		}
		if repair {
			// Bypass the in-memory cache to recover blocks from a second verified copy.
			for i, block := range part.Chunks {
				c.operation.Store(&operationProgress{"Download-Blöcke", int64(i), int64(len(part.Chunks)), false})
				if c.cancelled.Load() {
					return result, errors.New("Abgebrochen")
				}
				c.blockMu.Lock()
				delete(c.verified, block)
				c.blockMu.Unlock()
				err := c.fetch(block)
				if errors.Is(err, errPendingBlock) && c.internet != nil {
					err = c.internet.recoverBlock(block, filepath.Join(c.blocksDir(), block))
				}
				if err != nil {
					c.catalogRevision = ""
					return result, fmt.Errorf("Download-Cache unvollständig. Mit der Regie verbinden und erneut versuchen: %w", err)
				}
			}
		}
		reader, err := newBlockReader(part, c.blocksDir())
		if err != nil {
			return result, err
		}
		z, err := gameArchive(reader, reader.size)
		if err != nil {
			return result, fmt.Errorf("Download-Cache prüfen: %w", err)
		}
		for i, f := range z.File {
			c.operation.Store(&operationProgress{"Spieldateien", int64(i), int64(len(z.File)), false})
			if c.cancelled.Load() {
				return result, errors.New("Abgebrochen")
			}
			broken, err := inspectFile(root, f, p.Entry, repair)
			if err != nil {
				return result, fmt.Errorf("%s: %w", f.Name, err)
			}
			result.Checked++
			if broken {
				result.Damaged++
				if len(result.Files) < 10 {
					result.Files = append(result.Files, f.Name)
				}
				if repair {
					result.Repaired++
				}
			}
		}
	}
	if p.Runtime != nil {
		_, exe := runtimeFiles(p.Runner)
		rel := filepath.Join(".woz-runtime", "runtime", exe)
		result.Checked++
		missing := true
		if root != nil {
			st, e := root.Stat(rel)
			missing = e != nil || !st.Mode().IsRegular()
		}
		if missing {
			result.Damaged++
			result.Files = append(result.Files, rel)
		}
		if repair {
			if err := expandRuntime(dir, p.Runner); err != nil {
				return result, err
			}
			if missing {
				result.Repaired++
			}
		}
	}
	if repair {
		c.catalogRevision = ""
	}
	return result, nil
}

// When a cache block and its transfer copy share an inode, both can be damaged.
// Ask a connected Syncthing provider for that block only, then authenticate it
// against the controller's original content ID before replacing either copy.
func (p *preshare) recoverBlock(id, dst string) error {
	if !validID(id) {
		return errors.New("Ungültige Block-ID")
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.engine.app == nil {
		return errPendingBlock
	}
	engine := p.engine.app.Internals
	shares := slices.Clone(p.settings.Shares)
	for _, s := range p.lan {
		shares = append(shares, s)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	for _, s := range shares {
		if s.Mode != "receiveonly" {
			continue
		}
		file, ok, err := engine.GlobalFileInfo(s.ID, id)
		if err != nil || !ok || len(file.Blocks) == 0 || file.Size > chunkSize+64 {
			continue
		}
		var data []byte
		for i, block := range file.Blocks {
			if block.Offset != int64(len(data)) || block.Size <= 0 || len(data)+int(block.Size) > chunkSize+64 {
				break
			}
			peers, err := engine.BlockAvailability(s.ID, file, block)
			if err != nil {
				break
			}
			for _, peer := range peers {
				body, err := engine.DownloadBlock(ctx, peer.ID, s.ID, id, i, block, peer.FromTemporary)
				if err == nil && len(body) == int(block.Size) {
					data = append(data, body...)
					break
				}
			}
		}
		if hash(data) != id {
			continue
		}
		path := filepath.Join(p.folder(s), id)
		if err := atomicFile(path, func(f *os.File) error { _, err := f.Write(data); return err }); err != nil {
			return err
		}
		if err := atomicFile(dst, func(f *os.File) error { _, err := f.Write(data); return err }); err != nil {
			return err
		}
		return nil
	}
	return errPendingBlock
}
