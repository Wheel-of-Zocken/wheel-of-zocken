package main

import (
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"

	"github.com/kballard/go-shellquote"
)

type operationProgress struct {
	Label       string
	Done, Total int64
	Bytes       bool
}

type playStats struct {
	Favorite             bool
	LastPlayed, PlayedMS int64
}
type libraryGame struct {
	Minimum      *Minimum `json:",omitempty"`
	Requirements string   `json:",omitempty"`
	Mods         *Package `json:",omitempty"`
	playStats
	Event, Alias, Name, Command string
	Package                     Package
}
type librarySettings struct {
	Games, Downloads string
	Items            map[string]libraryGame
}
type gameInfo struct {
	Compatibility *Compatibility
	Requirements  string
	Server        *ServerProfile
	playStats
	Cover, Poster, Custom                         string
	ID, Name, Alias, Entry, Runner, Command, Path string
	Installed, Running, Current                   bool
}
type locationInfo struct {
	Path       string
	Size, Free int64
}
type libraryInfo struct {
	Games, Downloads locationInfo
	Items            []gameInfo
}

func (c *Client) loadLibrary() error {
	b, err := os.ReadFile(filepath.Join(c.cache, "library.json"))
	if err == nil {
		err = json.Unmarshal(b, &c.library)
	}
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	c.internet.downloads = c.library.Downloads
	return os.MkdirAll(c.blocksDir(), 0700)
}
func (c *Client) saveLibrary(next librarySettings) error {
	if err := saveJSON(filepath.Join(c.cache, "library.json"), next); err != nil {
		return err
	}
	c.library = next
	return nil
}
func (c *Client) remember(event string, g Card, p Package) error {
	if g.Name == "" || p.Entry == "" {
		return nil
	}
	if !fs.ValidPath(p.Entry) || !filepath.IsLocal(filepath.FromSlash(p.Entry)) || strings.Contains(p.Entry, "\\") {
		return errors.New("Ungültige Startdatei")
	}
	id := filepath.Base(c.dir(View{ID: event}, p))
	c.cacheArtwork(event, id, g)
	prev, ok := c.library.Items[id]
	if ok && prev.Requirements == g.Requirements && reflect.DeepEqual(prev.Minimum, g.Minimum) && prev.Name == g.Name && prev.Alias == g.Alias && (g.Mods == nil && prev.Mods == nil || g.Mods != nil && prev.Mods != nil && slices.Equal(prev.Mods.Key, g.Mods.Key)) {
		return nil
	}
	if c.library.Items == nil {
		c.library.Items = map[string]libraryGame{}
	}
	c.library.Items[id] = libraryGame{Minimum: g.Minimum, Requirements: g.Requirements, Mods: g.Mods, Event: event, Alias: g.Alias, Name: g.Name, Command: prev.Command, Package: p, playStats: prev.playStats}
	if err := c.saveLibrary(c.library); err != nil {
		if ok {
			c.library.Items[id] = prev
		} else {
			delete(c.library.Items, id)
		}
		return err
	}
	return nil
}
func (c *Client) info(storage bool) (libraryInfo, error) {
	var out libraryInfo
	out.Games.Path = c.gamesDir()
	out.Downloads.Path = c.blocksDir()
	if c.library.Downloads != "" {
		out.Downloads.Path = c.library.Downloads
	}
	if storage {
		for kind, row := range map[string]*locationInfo{"games": &out.Games, "downloads": &out.Downloads} {
			trees, err := c.trees(kind)
			if err != nil {
				return out, err
			}
			row.Size, err = treeSize(trees, kind == "downloads")
			if err != nil && !os.IsNotExist(err) {
				return out, err
			}
			row.Free = diskFree(row.Path)
			if row.Free < 0 {
				row.Free = diskFree(filepath.Dir(row.Path))
			}
		}
	}
	for id, g := range c.library.Items {
		if !validID(id) {
			continue
		}
		dir := filepath.Join(c.gamesDir(), id)
		st, err := os.Stat(filepath.Join(dir, filepath.FromSlash(g.Package.Entry)))
		var result *Compatibility
		if hw := c.hardware.Load(); hw != nil {
			available := true
			check := assess(Card{Available: &available, Minimum: g.Minimum}, *hw)
			result = &check
		}
		out.Items = append(out.Items, gameInfo{Compatibility: result, Requirements: g.Requirements, Server: g.Package.server(), ID: id, Name: g.Name, Alias: g.Alias, Entry: g.Package.Entry, Runner: g.Package.Runner, Command: g.Command, Path: dir, Installed: err == nil && st.Mode().IsRegular(), Running: c.running[id], Current: g.Event == c.connection().Event, playStats: g.playStats, Cover: c.artURL(id, "cover"), Poster: c.artURL(id, "poster"), Custom: c.artURL(id, "custom")})
	}
	slices.SortFunc(out.Items, func(a, b gameInfo) int { return strings.Compare(a.Name, b.Name) })
	return out, nil
}

func openDirectory(dir string) error {
	st, err := os.Stat(dir)
	if err != nil {
		return err
	}
	if !st.IsDir() {
		return errors.New("Kein Ordner")
	}
	switch runtime.GOOS {
	case "windows":
		return start(exec.Command("explorer.exe", dir))
	case "darwin":
		return start(exec.Command("open", dir))
	default:
		return start(exec.Command("xdg-open", dir))
	}
}

func launchArgs(command string, defaults []string) ([]string, error) {
	if strings.TrimSpace(command) == "" {
		return defaults, nil
	}
	if runtime.GOOS == "windows" {
		command = strings.ReplaceAll(command, `\`, `\\`)
	}
	words, err := shellquote.Split(command)
	if err != nil {
		return nil, err
	}
	var args []string
	expanded := false
	for _, word := range words {
		if word == "%command%" {
			if expanded {
				return nil, errors.New("%command% nur einmal verwenden")
			}
			args = append(args, defaults...)
			expanded = true
		} else {
			args = append(args, word)
		}
	}
	if len(args) == 0 || args[0] == "" {
		return nil, errors.New("Startbefehl fehlt")
	}
	return args, nil
}

type libraryRequest struct{ Op, ID, Path, Kind, Command string }

func (c *Client) handleLibrary(w http.ResponseWriter, r *http.Request) {
	var in libraryRequest
	if err := readBody(w, r, &in); err != nil {
		respond(w, nil, err)
		return
	}
	if in.Op == "cancel" {
		if c.operation.Load() != nil {
			c.cancelled.Store(true)
		}
		respond(w, true, nil)
		return
	}
	if in.Op == "progress" {
		respond(w, c.operation.Load(), nil)
		return
	}
	if in.Op == "browse" {
		out, err := browse(in.Path)
		respond(w, out, err)
		return
	}
	c.disk.Lock()
	defer c.disk.Unlock()
	c.cancelled.Store(false)
	defer c.operation.Store(nil)
	out, err := c.libraryAction(in)
	respond(w, out, err)
}
func (c *Client) libraryAction(in libraryRequest) (any, error) {
	switch in.Op {
	case "list", "storage":
		return c.info(in.Op == "storage")
	case "move":
		return true, c.move(in.Kind, in.Path)
	}
	g, ok := c.library.Items[in.ID]
	if !validID(in.ID) || !ok {
		return nil, errors.New("Spiel nicht in der Bibliothek")
	}
	switch in.Op {
	case "running":
		return c.running[in.ID], nil
	case "resetArt":
		err := os.Remove(c.artFile(in.ID, "custom"))
		if os.IsNotExist(err) {
			err = nil
		}
		return true, err
	case "favorite":
		g.Favorite = !g.Favorite
		return g.Favorite, c.updateGame(in.ID, g)
	case "open":
		return true, openDirectory(filepath.Join(c.gamesDir(), in.ID))
	case "verify", "repair":
		return c.check(in.ID, g.Package, in.Op == "repair")
	case "command":
		if g.Package.Runner == "web" {
			return nil, errors.New("Browserspiel")
		}
		if _, err := launchArgs(in.Command, []string{g.Package.Entry}); err != nil {
			return nil, err
		}
		g.Command = strings.TrimSpace(in.Command)
		return true, c.updateGame(in.ID, g)
	case "play":
		l := c.connection()
		return true, c.startGame(l, g.Event, g.Alias, g.Package)
	}
	return nil, errors.New("Unbekannte Aktion")
}

func (c *Client) updateGame(id string, g libraryGame) error {
	before := c.library.Items[id]
	c.library.Items[id] = g
	if err := c.saveLibrary(c.library); err != nil {
		c.library.Items[id] = before
		return err
	}
	return nil
}
func (c *Client) trackPlay(id string, started, elapsed int64) {
	if g, ok := c.library.Items[id]; ok {
		g.LastPlayed = started
		g.PlayedMS += elapsed
		if err := c.updateGame(id, g); err != nil {
			log.Print(err)
		}
	}
}
