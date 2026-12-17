package main

import (
	"archive/zip"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/klauspost/compress/zstd"
)

const chunkSize = 2 << 20

type Package struct {
	Unpacked int64          `json:",omitempty"`
	Profile  *LaunchProfile `json:",omitempty"`
	// Mode separates local launch settings, saves and statistics for variants
	// that reference exactly the same encrypted archives.
	Mode          string   `json:",omitempty"`
	Runtime       *Package `json:",omitempty"`
	Chunks        []string
	Bytes         int64
	Entry, Runner string
	Key           []byte
	Shared        *Package `json:",omitempty"`
}
type Game struct {
	Mods                                            *Package `json:",omitempty"`
	Minimum                                         map[string]Minimum
	SourceURL                                       string
	Alias, Name, Requirements, Rules, Cover, Poster string
	Teams, MinPerTeam, MaxPerTeam                   int
	Packages                                        map[string]Package
}
type Source struct {
	Directory, Entry, Runner string
	Profile                  *LaunchProfile
}
type Recipe struct {
	Base, ServerDirectory                           string
	Profile                                         *LaunchProfile
	Minimum                                         map[string]Minimum
	SourceURL                                       string
	Alias, Name, Requirements, Rules, Cover, Poster string
	Teams, MinPerTeam, MaxPerTeam                   int
	Common                                          string
	Platforms                                       map[string]Source
}

func randomBytes(n int) []byte {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return b
}
func hash(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }
func atomicFile(path string, write func(*os.File) error) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".partial-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = write(f)
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}
func saveJSON(path string, v any) error {
	return atomicFile(path, func(f *os.File) error { return json.NewEncoder(f).Encode(v) })
}
func gcm(key []byte) (cipher.AEAD, error) {
	b, e := aes.NewCipher(key)
	if e != nil {
		return nil, e
	}
	return cipher.NewGCM(b)
}

// Retain ZIP's per-file index for random access during verify and repair.
// Register codecs on each archive, never on the process-wide ZIP registry.
var encodeGameFile = zstd.ZipCompressor(zstd.WithEncoderLevel(zstd.SpeedBetterCompression), zstd.WithEncoderConcurrency(1), zstd.WithZeroFrames(true))
var decodeGameFile = zstd.ZipDecompressor(zstd.WithDecoderMaxMemory(128 << 20))

func gameArchive(reader io.ReaderAt, size int64) (*zip.Reader, error) {
	z, err := zip.NewReader(reader, size)
	if err != nil {
		return nil, err
	}
	for _, f := range z.File {
		if f.Method != zstd.ZipMethodWinZip {
			return nil, fmt.Errorf("Nur Zstandard-Spielpakete werden unterstützt. Bitte die Sammlung neu packen.")
		}
	}
	z.RegisterDecompressor(zstd.ZipMethodWinZip, decodeGameFile)
	return z, nil
}

func pack(src fs.FS, entry, storage string) (Package, error) {
	p := Package{Key: randomBytes(32), Entry: entry}
	if st, e := fs.Stat(src, entry); entry != "" && (e != nil || !st.Mode().IsRegular()) {
		return p, fmt.Errorf("Startdatei fehlt: %s", entry)
	}
	tmp, e := os.CreateTemp("", "zockrad-*.zip")
	if e != nil {
		return p, e
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()
	z := zip.NewWriter(tmp)
	z.RegisterCompressor(zstd.ZipMethodWinZip, encodeGameFile)
	e = fs.WalkDir(src, ".", func(path string, d fs.DirEntry, e error) error {
		if e != nil || d.IsDir() {
			return e
		}
		info, e := d.Info()
		if e != nil {
			return e
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("Nur reguläre Dateien unterstützt: %s", path)
		}
		h, e := zip.FileInfoHeader(info)
		if e != nil {
			return e
		}
		p.Unpacked += info.Size()
		h.Name = path
		h.Method = zstd.ZipMethodWinZip
		w, e := z.CreateHeader(h)
		if e != nil {
			return e
		}
		f, e := src.Open(path)
		if e != nil {
			return e
		}
		defer f.Close()
		_, e = io.Copy(w, f)
		return e
	})
	if e != nil {
		return p, e
	}
	if e = z.Close(); e != nil {
		return p, e
	}
	if _, e = tmp.Seek(0, 0); e != nil {
		return p, e
	}
	a, _ := gcm(p.Key)
	buf := make([]byte, chunkSize)
	for {
		n, e := io.ReadFull(tmp, buf)
		if e == io.EOF {
			break
		}
		if e != nil && e != io.ErrUnexpectedEOF {
			return p, e
		}
		nonce := randomBytes(a.NonceSize())
		data := a.Seal(nonce, nonce, buf[:n], nil)
		id := hash(data)
		if e = atomicFile(filepath.Join(storage, id), func(f *os.File) error { _, e := f.Write(data); return e }); e != nil {
			return p, e
		}
		p.Chunks = append(p.Chunks, id)
		p.Bytes += int64(len(data))
	}
	return p, nil
}
func validID(s string) bool { _, e := hex.DecodeString(s); return len(s) == 64 && e == nil }
func install(p Package, cache, target string) error {
	return installWithExtra(context.Background(), nil, p, cache, target, nil)
}
func installWithExtra(ctx context.Context, trace *launchTrace, p Package, cache, target string, extra *Package) error {
	if !fs.ValidPath(p.Entry) || !filepath.IsLocal(filepath.FromSlash(p.Entry)) {
		return fmt.Errorf("Ungültige Startdatei")
	}
	dir, e := os.MkdirTemp(filepath.Dir(target), ".install-*")
	if e != nil {
		return e
	}
	defer os.RemoveAll(dir)
	if p.Shared != nil {
		if e = extract(ctx, trace, "Basisdateien", *p.Shared, cache, dir); e != nil {
			return e
		}
	}
	if len(p.Chunks) > 0 {
		if e = extract(ctx, trace, "Plattformdateien", p, cache, dir); e != nil {
			return e
		}
	}
	if p.Runtime != nil {
		if e = extract(ctx, trace, "Laufzeitarchiv", *p.Runtime, cache, dir); e != nil {
			return e
		}
		if e = expandRuntimeContext(ctx, trace, dir, p.Runner); e != nil {
			return e
		}
	}
	if extra != nil {
		if err := extract(ctx, trace, "Serverzusätze", *extra, cache, dir); err != nil {
			return err
		}
	}
	path := filepath.Join(dir, filepath.FromSlash(p.Entry))
	if e = os.Chmod(path, 0700); e != nil {
		return e
	}
	return os.Rename(dir, target)
}
func extract(ctx context.Context, trace *launchTrace, label string, p Package, cache, dir string) error {
	reader, e := newBlockReader(p, cache)
	if e != nil {
		return e
	}
	z, e := gameArchive(reader, reader.size)
	if e != nil {
		return e
	}
	trace.step(label + " entschlüsseln und entpacken")
	meter := unpackProgress{ctx: ctx, trace: trace}
	for _, f := range z.File {
		meter.total += int64(f.UncompressedSize64)
	}
	for _, f := range z.File {
		if err := meter.advance(0, f.Name); err != nil {
			return err
		}
		rel := filepath.FromSlash(f.Name)
		if !fs.ValidPath(f.Name) || !filepath.IsLocal(rel) || strings.Contains(f.Name, "\\") || !f.Mode().IsRegular() {
			return fmt.Errorf("Ungültiger Archivpfad")
		}
		out := filepath.Join(dir, rel)
		if e = os.MkdirAll(filepath.Dir(out), 0700); e != nil {
			return e
		}
		e = func() error {
			r, e := f.Open()
			if e != nil {
				return e
			}
			defer r.Close()
			w, e := os.OpenFile(out, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600|f.Mode().Perm()&0111)
			if e != nil {
				return e
			}
			var dst io.Writer = w
			if trace != nil {
				dst = io.MultiWriter(w, &meter)
			}
			_, e = io.Copy(dst, r)
			ce := w.Close()
			if e != nil {
				return e
			}
			return ce
		}()
		if e != nil {
			return e
		}
	}
	for i, checked := range reader.checked {
		if !checked {
			if e = reader.load(i); e != nil {
				return e
			}
		}
	}
	return nil
}
