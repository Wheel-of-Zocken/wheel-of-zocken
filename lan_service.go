package main

// The optional system service starts only its own protected helper. It never
// accepts executable paths, shell commands, event invitations or game data.
import (
	"bufio"
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/mod/semver"
)

const brokerAddress = "127.0.0.1:47832"

var driverHash string

type serviceRequest struct {
	Port            int
	Nonce, Digest   string
	Signature       []byte
	Manifest, Proof []byte
	Size, Driver    int64
}
type installedLAN struct{ Owner, Version, Digest, Driver string }

func serviceFile(name string) string { return filepath.Join(serviceHome(), name) }
func toolName(name string) string {
	if runtime.GOOS == "windows" {
		return name + ".exe"
	}
	return name
}
func serviceKey() string {
	home, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(profileDir(home), "lan-owner.key")
}
func signMessage(challenge string, r serviceRequest) []byte {
	r.Signature = nil
	b, _ := json.Marshal(r)
	return append([]byte("zockrad-lan-v1/"+challenge+"/"), b...)
}
func verifiedTool(path, digest string) ([]byte, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if !validID(digest) || hash(b) != digest {
		return nil, errors.New("Unpassende LAN-Datei")
	}
	return b, nil
}
func verifyDrivers(dir, digest string) ([]byte, error) {
	dll, err := os.ReadFile(filepath.Join(dir, "wintun.dll"))
	if err != nil {
		return nil, err
	}
	data := append(binary.BigEndian.AppendUint32(nil, uint32(len(dll))), dll...)
	if runtime.GOARCH == "amd64" {
		driver, err := os.ReadFile(filepath.Join(dir, "WinDivert64.sys"))
		if err != nil {
			return nil, err
		}
		data = append(data, driver...)
	}
	if hash(data) != digest {
		return nil, errors.New("Unpassende LAN-Treiber")
	}
	return data, nil
}
func putTool(path string, data []byte) error {
	return atomicFile(path, func(f *os.File) error {
		if err := f.Chmod(0755); err != nil {
			return err
		}
		_, err := f.Write(data)
		return err
	})
}
func (s installedLAN) tool(name string) string { return filepath.Join(serviceHome(), s.Digest, name) }
func (s installedLAN) save(helper, dll []byte) error {
	if hash(helper) != s.Digest || runtime.GOOS == "windows" && hash(dll) != s.Driver {
		return errors.New("Ungültige LAN-Prüfsumme")
	}
	if err := putTool(s.tool(toolName("zockrad-lan")), helper); err != nil {
		return err
	}
	if runtime.GOOS == "windows" {
		if len(dll) < 4 {
			return errors.New("Treiber fehlen")
		}
		size := 4 + int(binary.BigEndian.Uint32(dll))
		if size > len(dll) {
			return errors.New("Treiber unvollständig")
		}
		if runtime.GOARCH == "amd64" {
			if err := putTool(s.tool("WinDivert64.sys"), dll[size:]); err != nil {
				return err
			}
		}
		if err := putTool(s.tool("wintun.dll"), dll[4:size]); err != nil {
			return err
		}
	}
	return saveJSON(serviceFile("service.json"), s)
}
func installLAN(owner string) error {
	if !validID(owner) || !validID(helperHash) {
		return errors.New("Signierter Build erforderlich")
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	tool, err := helperPath()
	if err != nil {
		return err
	}
	helper, err := verifiedTool(tool, helperHash)
	if err != nil {
		return err
	}
	var dll []byte
	if runtime.GOOS == "windows" {
		dll, err = verifyDrivers(filepath.Dir(tool), driverHash)
		if err != nil {
			return err
		}
	}
	data, err := os.ReadFile(exe)
	if err != nil {
		return err
	}
	if err = os.Mkdir(serviceHome(), 0700); err != nil {
		return fmt.Errorf("Dienst zuerst entfernen: %w", err)
	}
	s := installedLAN{owner, version, helperHash, driverHash}
	if managedBroker() {
		if err = saveJSON(serviceFile("service.json"), s); err == nil {
			err = registerLANService()
		}
		if err != nil {
			os.RemoveAll(serviceHome())
		}
		return err
	}
	if err = s.save(helper, dll); err != nil {
		return err
	}
	if err = putTool(serviceFile(toolName("broker")), data); err != nil {
		return err
	}
	if err = registerLANService(); err != nil {
		os.RemoveAll(serviceHome())
		return err
	}
	return nil
}
func serviceMain(args []string) error {
	switch args[0] {
	case "-lan-service":
		return runLANService()
	case "-lan-install":
		if len(args) == 2 {
			return installLAN(args[1])
		}
	case "-lan-restart":
		return restartLANService()
	case "-lan-remove":
		if err := unregisterLANService(); err != nil {
			return err
		}
		return os.RemoveAll(serviceHome())
	}
	return errors.New("Ungültige Dienstaktion")
}

func (s *installedLAN) upgrade(in serviceRequest, reader io.Reader) error {
	channel := releaseChannel(s.Version)
	rel, err := signedRelease(in.Manifest, in.Proof, channel, runtime.GOOS, runtime.GOARCH)
	if err != nil {
		return err
	}
	if semver.Compare("v"+rel.Version, "v"+s.Version) <= 0 || in.Digest != rel.Helper || !validID(rel.Helper) || in.Size < 1 || in.Size > 128<<20 || in.Driver < 0 || in.Driver > 8<<20 {
		return errors.New("Unzulässiges Dienstupdate")
	}
	helper, dll := make([]byte, in.Size), make([]byte, in.Driver)
	if _, err = io.ReadFull(reader, helper); err != nil {
		return err
	}
	if _, err = io.ReadFull(reader, dll); err != nil {
		return err
	}
	next := installedLAN{s.Owner, rel.Version, rel.Helper, rel.Driver}
	if err = next.save(helper, dll); err != nil {
		return err
	}
	if s.Digest != next.Digest && validID(s.Digest) {
		os.RemoveAll(serviceFile(s.Digest))
	}
	// Owner is immutable. New requests authenticate before taking the
	// adapter lock so a running helper cannot suppress health checks.
	s.Version, s.Digest, s.Driver = next.Version, next.Digest, next.Driver
	return nil
}
func (s *installedLAN) handle(ctx context.Context, c net.Conn, adapter *sync.Mutex) error {
	c.SetDeadline(time.Now().Add(10 * time.Second))
	challenge := token()
	if _, err := fmt.Fprintln(c, challenge); err != nil {
		return err
	}
	reader := bufio.NewReaderSize(c, 320<<10)
	line, err := reader.ReadSlice('\n')
	if err != nil {
		return err
	}
	var in serviceRequest
	if err = json.Unmarshal(line, &in); err != nil {
		return err
	}
	key, err := hex.DecodeString(s.Owner)
	if err != nil || len(key) != ed25519.PublicKeySize || !ed25519.Verify(key, signMessage(challenge, in), in.Signature) {
		return errors.New("Unbekanntes Profil")
	}
	if !adapter.TryLock() {
		_, err = fmt.Fprintln(c, "busy")
		return err
	}
	defer adapter.Unlock()
	// Reserved, owner-signed operation with no port or executable arguments.
	if in.probe() {
		reply := "ready"
		if in.Digest != s.Digest || !validID(s.Digest) {
			reply = "mismatch"
		}
		_, err = fmt.Fprintln(c, reply)
		return err
	}
	if in.Size != 0 {
		if managedBroker() {
			return errors.New("Systempaket")
		}
		if err = s.upgrade(in, reader); err != nil {
			return err
		}
		_, err = fmt.Fprintln(c, "ok")
		return err
	}
	if in.Port < 1024 || in.Port > 65535 || !validID(in.Nonce) || in.Digest != s.Digest {
		return errors.New("Falsche Version")
	}
	path := s.tool(toolName("zockrad-lan"))
	if managedBroker() {
		path = filepath.Join(filepath.Dir(mustBrokerPath()), "zockrad-lan")
	}
	if _, err = verifiedTool(path, s.Digest); err != nil {
		return err
	}
	if runtime.GOOS == "windows" {
		if _, err = verifyDrivers(filepath.Dir(path), s.Driver); err != nil {
			return err
		}
	}
	cmd := exec.CommandContext(ctx, path, strconv.Itoa(in.Port), in.Nonce)
	cmd.Dir = filepath.Dir(path)
	if err = cmd.Start(); err != nil {
		return err
	}
	fmt.Fprintln(c, "ok")
	c.Close()
	return cmd.Wait()
}
func mustBrokerPath() string { exe, _ := os.Executable(); return exe }
func managedBroker() bool {
	return runtime.GOOS == "linux" && strings.HasPrefix(mustBrokerPath(), "/nix/store/")
}
func serveLAN(ctx context.Context) error {
	data, err := os.ReadFile(serviceFile("service.json"))
	if err != nil {
		return err
	}
	var s installedLAN
	if err = json.Unmarshal(data, &s); err != nil {
		return err
	}
	if managedBroker() {
		s.Digest = helperHash
	}
	ln, err := net.Listen("tcp4", brokerAddress)
	if err != nil {
		return err
	}
	defer ln.Close()
	stop := context.AfterFunc(ctx, func() { ln.Close() })
	defer stop()
	var wg sync.WaitGroup
	defer wg.Wait()
	// Only one adapter per machine. Bound concurrent unauthenticated traffic.
	slots := make(chan struct{}, 4)
	var mu sync.Mutex
	for {
		c, err := ln.Accept()
		if err != nil {
			return ctx.Err()
		}
		select {
		case slots <- struct{}{}:
		default:
			c.Close()
			continue
		}
		wg.Go(func() {
			defer func() { c.Close(); <-slots }()
			_ = s.handle(ctx, c, &mu)
		})
	}
}
func (r serviceRequest) probe() bool {
	return r.Port == 0 && r.Size == 0 && r.Driver == 0 && r.Nonce == "health"
}

var errBrokerBusy = errors.New("LAN-Dienst belegt")

func probeService() error {
	return useLANService(serviceRequest{Nonce: "health", Digest: helperHash}, nil, nil)
}

func useLANService(in serviceRequest, helper, dll []byte) error {
	seed, err := os.ReadFile(serviceKey())
	if err != nil || len(seed) != ed25519.SeedSize {
		return errors.New("Kein Dienstprofil")
	}
	c, err := net.DialTimeout("tcp4", brokerAddress, time.Second)
	if err != nil {
		return errors.New("LAN-Dienst nicht erreichbar")
	}
	defer c.Close()
	timeout := 15 * time.Second
	if in.probe() {
		timeout = 1500 * time.Millisecond
	}
	c.SetDeadline(time.Now().Add(timeout))
	return serviceExchange(c, seed, in, helper, dll)
}
func serviceExchange(c net.Conn, seed []byte, in serviceRequest, helper, dll []byte) error {
	reader := bufio.NewReader(c)
	line, err := reader.ReadSlice('\n')
	if err != nil || len(line) != 49 {
		return errors.New("LAN-Dienst antwortet nicht")
	}
	in.Size, in.Driver = int64(len(helper)), int64(len(dll))
	in.Signature = ed25519.Sign(ed25519.NewKeyFromSeed(seed), signMessage(strings.TrimSpace(string(line)), in))
	if err = json.NewEncoder(c).Encode(in); err != nil {
		return err
	}
	for _, data := range [][]byte{helper, dll} {
		if _, err = io.Copy(c, bytes.NewReader(data)); err != nil {
			return err
		}
	}
	line, err = reader.ReadSlice('\n')
	if err == nil && string(line) == "busy\n" {
		return errBrokerBusy
	}
	if in.probe() {
		switch string(line) {
		case "ready\n":
			return nil
		case "mismatch\n":
			return errors.New("LAN-Dienst und Netzwerkhelfer passen nicht zusammen")
		}
		return errors.New("LAN-Dienst nicht bestätigt. Dienst entfernen und neu einrichten.")
	}
	if err != nil || string(line) != "ok\n" {
		return errors.New("Dienst belegt oder Version abweichend")
	}
	return nil
}
func configureLANService(remove bool) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if remove {
		if err = elevateService(exe, "-lan-remove", ""); err != nil {
			return err
		}
		return os.Remove(serviceKey())
	}
	seed := randomBytes(ed25519.SeedSize)
	owner := hex.EncodeToString(ed25519.NewKeyFromSeed(seed).Public().(ed25519.PublicKey))
	if err = elevateService(exe, "-lan-install", owner); err != nil {
		return err
	}
	return atomicFile(serviceKey(), func(f *os.File) error { _, err := f.Write(seed); return err })
}
func refreshLANService(rel releaseFile, stage string) error {
	if _, err := os.Stat(serviceKey()); err != nil || rel.Helper == helperHash && rel.Driver == driverHash {
		return nil
	}
	if runtime.GOOS == "darwin" {
		stage = filepath.Join(stage, "Zockrad.app/Contents/MacOS")
	}
	helper, err := verifiedTool(filepath.Join(stage, toolName("zockrad-lan")), rel.Helper)
	if err != nil {
		return err
	}
	var dll []byte
	if runtime.GOOS == "windows" {
		dll, err = verifyDrivers(stage, rel.Driver)
		if err != nil {
			return err
		}
	}
	return useLANService(serviceRequest{Manifest: rel.Data, Proof: rel.Signature, Digest: rel.Helper}, helper, dll)
}
