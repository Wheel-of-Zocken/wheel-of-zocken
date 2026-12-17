package main

import (
	"context"
	"crypto/tls"
	"errors"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"sync"
	"time"

	"github.com/syncthing/syncthing/lib/config"
	"github.com/syncthing/syncthing/lib/events"
	"github.com/syncthing/syncthing/lib/protocol"
	"github.com/syncthing/syncthing/lib/svcutil"
	st "github.com/syncthing/syncthing/lib/syncthing"
)

type syncEngine struct {
	// Allow integration tests to isolate transport after building and checking
	// the same Syncthing configuration used by the desktop.
	configureTransport func(*config.Configuration)
	lastErr            error
	app                *st.App
	cfg                config.Wrapper
	cert               tls.Certificate
	port               int
	cancel             context.CancelFunc
	wg                 sync.WaitGroup
	relayMu            sync.Mutex
	relay              string
}

func (p *preshare) identity() error {
	if p.id != "" {
		return nil
	}
	home := filepath.Join(p.root, "engine")
	if err := os.MkdirAll(home, 0700); err != nil {
		return err
	}
	certPath, keyPath := filepath.Join(home, "cert.pem"), filepath.Join(home, "key.pem")
	cert, err := tls.LoadX509KeyPair(certPath, keyPath)
	if errors.Is(err, os.ErrNotExist) {
		if _, ce := os.Stat(certPath); os.IsNotExist(ce) {
			if _, ke := os.Stat(keyPath); os.IsNotExist(ke) {
				cert, err = st.GenerateCertificate(certPath, keyPath)
			}
		}
	}
	if err != nil {
		return err
	}
	ln, err := net.Listen("tcp4", ":0")
	if err != nil {
		return err
	}
	p.engine.port = ln.Addr().(*net.TCPAddr).Port
	ln.Close()
	p.engine.cert = cert
	p.id = protocol.NewDeviceID(cert.Certificate[0]).String()
	return nil
}

func (p *preshare) configuration() (config.Configuration, error) {
	myID := protocol.NewDeviceID(p.engine.cert.Certificate[0])
	cfg := config.New(myID)
	cfg.GUI.Enabled = false
	opt := &cfg.Options
	lim := p.settings.Limits
	opt.MaxRecvKbps, opt.MaxSendKbps = lim.Down, lim.Up
	opt.LimitBandwidthInLan = true
	if p.matching && lim.Auto {
		if opt.MaxRecvKbps == 0 || opt.MaxRecvKbps > 256 {
			opt.MaxRecvKbps = 256
		}
		if opt.MaxSendKbps == 0 || opt.MaxSendKbps > 128 {
			opt.MaxSendKbps = 128
		}
	}
	wan := p.settings.Enabled
	opt.GlobalAnnEnabled = wan
	opt.LocalAnnEnabled = false
	// Retry LAN peers promptly when the other machine is still binding its listener.
	if !wan {
		opt.ReconnectIntervalS = 5
	}
	opt.RelaysEnabled = wan
	opt.NATEnabled = wan
	// Syncthing 2.2.0 races on err when runStunForServer is cancelled
	// during Discover (lib/stun/stun.go:155). Keep port mapping and
	// relay fallback enabled, but skip STUN until the upstream fix.
	opt.StunKeepaliveStartS = 0
	opt.SetLowPriority = false
	opt.StartBrowser = false
	opt.CREnabled = false
	opt.URAccepted = -1
	opt.AutoUpgradeIntervalH = 0
	opt.RawListenAddresses = []string{"tcp://:" + strconv.Itoa(p.engine.port)}
	if wan {
		opt.RawListenAddresses = append(opt.RawListenAddresses, "quic://:0", "dynamic+https://relays.syncthing.net/endpoint")
		if validRelay(p.settings.LocalRelay) {
			opt.RawListenAddresses = append(opt.RawListenAddresses, p.settings.LocalRelay)
		}
	}
	type membership struct {
		s   internetShare
		wan map[string]bool
	}
	merged := map[string]membership{}
	if wan {
		for _, s := range p.settings.Shares {
			allow := map[string]bool{}
			for _, id := range s.Devices {
				allow[id] = true
			}
			merged[s.ID] = membership{s, allow}
		}
	}
	for _, s := range p.lan {
		m, ok := merged[s.ID]
		if !ok {
			merged[s.ID] = membership{s, nil}
			continue
		}
		m.s.Devices = append(slices.Clone(m.s.Devices), s.Devices...)
		merged[s.ID] = m
	}
	nodeAddresses := map[string]string{}
	nodeRelays := map[string]string{}
	for _, n := range p.settings.Nodes {
		if n.Address == "" && !(wan && n.Internet) {
			continue
		}
		m, ok := merged[n.Share.ID]
		if !ok {
			m.s = n.Share
		}
		if m.s.Mode != "sendonly" {
			return cfg, errors.New("Konflikt mit empfangenem Verteilerordner")
		}
		m.s.Devices = append(slices.Clone(m.s.Devices), n.Device)
		if n.Internet && wan {
			if m.wan == nil {
				m.wan = map[string]bool{}
			}
			m.wan[n.Device] = true
			if validRelay(n.Relay) {
				nodeRelays[n.Device] = n.Relay
			}
		}
		if n.Address != "" {
			nodeAddresses[n.Device] = n.Address
		}
		merged[n.Share.ID] = m
	}
	for _, m := range merged {
		s := m.s
		f := cfg.Defaults.Folder.Copy()
		f.ID = s.ID
		f.Path = p.folder(s)
		f.IgnorePerms = true
		// Snapshots are immutable. The initial scan indexes local blocks, and BEP
		// index updates drive all subsequent transfers.
		f.FSWatcherEnabled = false
		// Immutable snapshots need no settling time for in-place edits.
		f.PullerDelayS = 0
		// Overlap independent block reads and writes within the existing
		// Syncthing request and memory budgets.
		f.Copiers = 4
		if s.Mode == "sendonly" {
			f.Type = config.FolderTypeSendOnly
		} else {
			f.Type = config.FolderTypeReceiveOnly
			f.Paused = lim.Paused
		}
		if err := os.MkdirAll(f.Path, 0700); err != nil {
			return cfg, err
		}
		f.Devices = []config.FolderDeviceConfiguration{{DeviceID: myID}}
		devices := slices.Clone(s.Devices)
		slices.Sort(devices)
		for _, id := range slices.Compact(devices) {
			if id == p.id {
				continue
			}
			remote, err := protocol.DeviceIDFromString(id)
			if err != nil {
				return cfg, err
			}
			d, _, ok := cfg.Device(remote)
			if !ok {
				d = cfg.Defaults.Device.Copy()
				d.DeviceID = remote
				d.Addresses = nil
			}
			if address := p.addresses[id]; address != "" {
				d.Addresses = append(d.Addresses, address)
			}
			if addr := nodeAddresses[id]; addr != "" {
				d.Addresses = append(d.Addresses, addr)
			}
			if m.wan[id] {
				d.Addresses = append(d.Addresses, "dynamic")
				if hint := nodeRelays[id]; hint != "" {
					d.Addresses = append(d.Addresses, hint)
				}
				if hint := p.settings.RelayHints[id]; validRelay(hint) {
					d.Addresses = append(d.Addresses, hint)
				}
			}
			slices.Sort(d.Addresses)
			d.Addresses = slices.Compact(d.Addresses)
			if p.overlay.IsValid() {
				d.AllowedNetworks = []string{"!" + p.overlay.String(), "0.0.0.0/0", "::/0"}
			}
			cfg.SetDevice(d)
			f.Devices = append(f.Devices, config.FolderDeviceConfiguration{DeviceID: remote})
		}
		cfg.SetFolder(f)
	}
	return cfg, nil
}

func (e *syncEngine) relayAddress() string {
	e.relayMu.Lock()
	defer e.relayMu.Unlock()
	return e.relay
}

func (p *preshare) stopLocked() {
	e := &p.engine
	if e.app == nil {
		return
	}
	e.app.Stop(svcutil.ExitSuccess)
	e.cancel()
	e.wg.Wait()
	e.app = nil
	e.cfg = nil
	e.relayMu.Lock()
	e.relay = ""
	e.relayMu.Unlock()
}

func (p *preshare) apply() (err error) {
	defer func() { p.engine.lastErr = err }()
	if p.engine.app != nil && p.engine.app.Error() != nil {
		p.stopLocked()
	}
	if !p.active() {
		p.stopLocked()
		return nil
	}
	if err := p.identity(); err != nil {
		return err
	}
	cfg, err := p.configuration()
	if err != nil {
		return err
	}
	e := &p.engine
	if e.configureTransport != nil {
		e.configureTransport(&cfg)
	}
	if e.app != nil {
		wait, err := e.cfg.Modify(func(c *config.Configuration) { *c = cfg })
		if err == nil {
			wait.Wait()
		}
		return err
	}
	home := filepath.Join(p.root, "engine")
	db, err := st.OpenDatabase(filepath.Join(home, "index-v2"), 15*30*24*time.Hour)
	if err != nil {
		return err
	}
	logger := events.NewLogger()
	myID := protocol.NewDeviceID(e.cert.Certificate[0])
	wrapper := config.Wrap(filepath.Join(home, "config.xml"), cfg, myID, logger)
	app, err := st.New(wrapper, db, logger, e.cert, st.Options{NoUpgrade: true, DBMaintenanceInterval: 8 * time.Hour})
	if err != nil {
		db.Close()
		return err
	}
	ctx, cancel := context.WithCancel(context.Background())
	e.wg.Go(func() { _ = logger.Serve(ctx) })
	e.wg.Go(func() { _ = wrapper.Serve(ctx) })
	sub := logger.Subscribe(events.ListenAddressesChanged)
	e.wg.Go(func() {
		for {
			select {
			case <-ctx.Done():
				return
			case event, ok := <-sub.C():
				if !ok {
					return
				}
				data, _ := event.Data.(map[string]any)
				addresses, _ := data["wan"].([]*url.URL)
				for _, u := range addresses {
					if validRelay(u.String()) {
						e.relayMu.Lock()
						e.relay = u.String()
						e.relayMu.Unlock()
					}
				}
			}
		}
	})
	if err = app.Start(); err != nil {
		cancel()
		e.wg.Wait()
		return err
	}
	e.app, e.cfg, e.cancel = app, wrapper, cancel
	return nil
}
