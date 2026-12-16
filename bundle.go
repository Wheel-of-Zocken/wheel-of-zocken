package main

import (
	"archive/zip"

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
)

const chunkSize = 2 << 20

type Package struct {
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
type Source struct{ Directory, Entry, Runner string }
type Recipe struct {
	PropHunt                                        bool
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
func pack(src fs.FS, entry, storage string) (Package, error) {
	p := Package{Key: randomBytes(32), Entry: entry}
	if st, e := fs.Stat(src, entry); entry != "" && (e != nil || !st.Mode().IsRegular()) {
		return p, fmt.Errorf("Startdatei fehlt: %s", entry)
	}
	tmp, e := os.CreateTemp("", "woz-*.zip")
	if e != nil {
		return p, e
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()
	z := zip.NewWriter(tmp)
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
		h.Name = path
		h.Method = zip.Deflate
		if strings.HasPrefix(path, ".woz-runtime/") {
			h.Method = zip.Store
		}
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
	if !fs.ValidPath(p.Entry) || !filepath.IsLocal(filepath.FromSlash(p.Entry)) {
		return fmt.Errorf("Ungültige Startdatei")
	}
	dir, e := os.MkdirTemp(filepath.Dir(target), ".install-*")
	if e != nil {
		return e
	}
	defer os.RemoveAll(dir)
	if p.Shared != nil {
		if e = extract(*p.Shared, cache, dir); e != nil {
			return e
		}
	}
	if len(p.Chunks) > 0 {
		if e = extract(p, cache, dir); e != nil {
			return e
		}
	}
	if p.Runtime != nil {
		if e = extract(*p.Runtime, cache, dir); e != nil {
			return e
		}
		if e = expandRuntime(dir, p.Runner); e != nil {
			return e
		}
	}
	path := filepath.Join(dir, filepath.FromSlash(p.Entry))
	if e = os.Chmod(path, 0700); e != nil {
		return e
	}
	return os.Rename(dir, target)
}
func extract(p Package, cache, dir string) error {
	reader, e := newBlockReader(p, cache)
	if e != nil {
		return e
	}
	z, e := zip.NewReader(reader, reader.size)
	if e != nil {
		return e
	}
	for _, f := range z.File {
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
			_, e = io.Copy(w, r)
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

const demoRequirements = "Aktueller Browser · 128 MiB RAM"

func demoMinimum() map[string]Minimum {
	return map[string]Minimum{"web": {CPUAny: true, GPUAny: true, RAMMiB: 128}}
}
func demoGames(storage string) ([]Game, error) {
	games := []Game{
		{Alias: "vicious-rabbit", Name: "Signaljagd", Requirements: demoRequirements, Rules: "Öffnet die Arena. Klickt das aktive Radarfeld vor dem anderen Team an. Vergleicht nach Ablauf der Spielzeit eure Teamtreffer.", Teams: 2, MinPerTeam: 1, MaxPerTeam: 32},
		{Alias: "velvet-viper", Name: "Codeknacker", Requirements: demoRequirements, Rules: "Löst die angezeigte Zahlenfolge. Das erste Team mit der richtigen Antwort knackt den Code. Vergleicht nach Ablauf der Spielzeit eure Teamtreffer.", Teams: 2, MinPerTeam: 1, MaxPerTeam: 32}}
	for i, slug := range []string{"signal", "code"} {
		cover, e := assets.ReadFile("demo/" + slug + "/cover.svg")
		if e != nil {
			return nil, e
		}
		games[i].Minimum = demoMinimum()
		games[i].Cover = imageURI(cover, "image/svg+xml")
		src, _ := fs.Sub(assets, "demo/"+slug)
		p, e := pack(src, "index.html", storage)
		if e != nil {
			return nil, e
		}
		p.Runner = "web"
		games[i].Packages = map[string]Package{"web": p}
	}
	if pick(2) == 1 {
		games[0].Alias, games[1].Alias = games[1].Alias, games[0].Alias
	}
	return games, nil
}
