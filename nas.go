package main

import (
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/syncthing/syncthing/lib/protocol"
)

// A NAS is a normal Syncthing peer with its own immutable platform snapshot.
// The optional LAN endpoint is never included in an Internet invitation.
type nasShare struct {
	Device, Platform, Address, Relay string
	Internet                         bool
	Share                            internetShare
}
type nasRequest struct {
	Op, Device, Platform, Address, Folder, Relay string
	Internet                                     bool
}
type nasRow struct {
	nasShare
	State, Invite string
	Current       bool
}
type nasStatus struct {
	Controller string
	Rows       []nasRow
}

func (p *preshare) active() bool {
	return p.settings.Enabled || len(p.lan) > 0 || slices.ContainsFunc(p.settings.NAS, func(n nasShare) bool { return n.Address != "" })
}
func nasAddress(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", nil
	}
	if ip := net.ParseIP(raw); ip != nil {
		return "tcp://" + net.JoinHostPort(ip.String(), "22000"), nil
	}
	u, err := url.Parse("tcp://" + strings.TrimPrefix(raw, "tcp://"))
	if err != nil || u.Hostname() == "" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" || strings.Contains(u.Hostname(), ":") && net.ParseIP(u.Hostname()) == nil {
		return "", errors.New("NAS-Adresse als Hostname oder IP mit optionalem Port angeben")
	}
	port := u.Port()
	if port == "" {
		port = "22000"
	}
	if n, e := strconv.ParseUint(port, 10, 16); e != nil || n == 0 {
		return "", errors.New("Ungültiger Syncthing-Port")
	}
	return "tcp://" + net.JoinHostPort(u.Hostname(), port), nil
}

func (p *preshare) configureNAS(h *Host, in nasRequest) error {
	in.Device = strings.ToUpper(strings.TrimSpace(in.Device))
	switch in.Op {
	case "status":
		return nil
	case "remove":
		p.settings.NAS = slices.DeleteFunc(p.settings.NAS, func(n nasShare) bool { return n.Device == in.Device && n.Share.ID == in.Folder })
	case "add":
		if !validDevice(in.Device) || in.Device == p.id || !slices.Contains([]string{"linux", "windows", "darwin"}, in.Platform) {
			return errors.New("Syncthing-Geräte-ID und Plattform prüfen")
		}
		addr, err := nasAddress(in.Address)
		if err != nil {
			return err
		}
		if addr == "" && !in.Internet {
			return errors.New("LAN-Adresse eingeben oder Internet aktivieren")
		}
		s, err := p.snapshot(h, in.Platform)
		if err != nil {
			return err
		}
		relay := strings.TrimSpace(in.Relay)
		if relay != "" && (!in.Internet || !validRelay(relay)) {
			return errors.New("Öffentliche Relay-Adresse mit Geräte-ID prüfen")
		}
		n := nasShare{Device: in.Device, Platform: in.Platform, Address: addr, Internet: in.Internet, Share: s, Relay: relay}
		p.settings.NAS = slices.DeleteFunc(p.settings.NAS, func(old nasShare) bool { return old.Device == n.Device && old.Share.ID == s.ID })
		p.settings.NAS = append(p.settings.NAS, n)
		if n.Internet {
			p.settings.Enabled = true
		}
	default:
		return errors.New("Unbekannte NAS-Aktion")
	}
	if len(p.settings.Shares) == 0 && !slices.ContainsFunc(p.settings.NAS, func(n nasShare) bool { return n.Internet }) {
		p.settings.Enabled = false
	}
	return p.save()
}
func (p *preshare) nasStatus(h *Host) nasStatus {
	out := nasStatus{Controller: p.id}
	for _, n := range p.settings.NAS {
		plan, _, _ := snapshotPlan(h, n.Platform)
		row := nasRow{nasShare: n, Current: plan.ID == n.Share.ID, State: "Warte auf NAS"}
		if n.Internet {
			row.Invite = fmt.Sprintf("woz1/%s/%s/%s/%d", n.Platform, n.Device, n.Share.ID, n.Share.Bytes)
			if n.Relay != "" {
				row.Invite += "/" + base64.RawURLEncoding.EncodeToString([]byte(n.Relay))
			}
		}
		id, _ := protocol.DeviceIDFromString(n.Device)
		if n.Address == "" && !p.settings.Enabled {
			row.State = "Pausiert"
		} else if p.engine.lastErr != nil {
			row.State = p.engine.lastErr.Error()
		} else if app := p.engine.app; app != nil && app.Internals.IsConnectedTo(id) {
			row.State = "Verbunden · Freigabe prüfen"
			if c, e := app.Internals.Completion(id, n.Share.ID); e == nil && c.GlobalBytes == n.Share.Bytes && c.Sequence > 0 {
				row.State = fmt.Sprintf("Auf dem NAS · %d %%", int(c.CompletionPct))
			}
		}
		out.Rows = append(out.Rows, row)
	}
	return out
}
func (a *App) nasHandler(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	h := a.host
	a.mu.Unlock()
	if h == nil {
		http.NotFound(w, r)
		return
	}
	var in nasRequest
	if e := readBody(w, r, &in); e != nil {
		respond(w, nil, e)
		return
	}
	p := a.internet
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := p.identity(); err != nil {
		respond(w, nil, err)
		return
	}
	if err := p.configureNAS(h, in); err != nil {
		respond(w, nil, err)
		return
	}
	respond(w, p.nasStatus(h), nil)
}
