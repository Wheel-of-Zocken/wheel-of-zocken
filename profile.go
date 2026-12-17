package main

import (
	"errors"
	"io/fs"
	"net"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
)

// Profiles travel with the unlocked package. Every argument is a separate
// string. No shell is involved in substitutions or process startup.
type LaunchProfile struct {
	Environment    []string `json:",omitempty"`
	Args, JoinArgs []string
	Server         *ServerProfile
}
type ServerProfile struct {
	Entry         string
	Args          []string
	Port          int
	Protocol      string
	OptionLabel   string
	Choices       []string
	ReadyLog      string
	ReadyContains []string
}

func (g Game) localPackage() Package { return g.Packages[runtime.GOOS] }
func (p Package) server() *ServerProfile {
	if p.Profile == nil {
		return nil
	}
	return p.Profile.Server
}
func validEntry(name string) bool {
	return name != "." && fs.ValidPath(name) && filepath.IsLocal(filepath.FromSlash(name)) && !strings.ContainsAny(name, "\\\x00")
}
func (s *ServerProfile) validate() error {
	if s == nil || !validEntry(s.Entry) || s.Port < 1 || s.Port > 65535 || (s.Protocol != "" && s.Protocol != "udp" && s.Protocol != "tcp") {
		return errors.New("Server benötigt eine relative Startdatei, einen Port und TCP oder UDP")
	}
	if s.ReadyLog != "" && !validEntry(s.ReadyLog) || (s.ReadyLog == "") != (len(s.ReadyContains) == 0) || slices.Contains(s.ReadyContains, "") {
		return errors.New("Bereitschaft erfordert eine relative Logdatei und Suchtext")
	}
	if slices.Contains(s.Choices, "") || len(s.Choices) == 0 && slices.ContainsFunc(append(slices.Clone(s.Args), s.ReadyContains...), func(arg string) bool { return strings.Contains(arg, "{choice}") }) {
		return errors.New("Serverauswahl fehlt")
	}
	return nil
}
func (s *ServerProfile) allows(choice string) bool {
	return s.validate() == nil && (len(s.Choices) == 0 && choice == "" || slices.Contains(s.Choices, choice))
}
func (s *ServerProfile) port() string    { return strconv.Itoa(s.Port) }
func (s *ServerProfile) address() string { return net.JoinHostPort(lanAddress(), s.port()) }
func expandArgs(args []string, host, port, choice string) []string {
	replace := strings.NewReplacer("{host}", host, "{port}", port, "{address}", net.JoinHostPort(host, port), "{choice}", choice)
	out := make([]string, len(args))
	for i, a := range args {
		out[i] = replace.Replace(a)
	}
	return out
}
func (p Package) joinArgs(host, port string) []string {
	if p.Profile == nil {
		return nil
	}
	return expandArgs(p.Profile.JoinArgs, host, port, "")
}
