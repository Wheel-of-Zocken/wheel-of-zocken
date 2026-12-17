package main

import (
	"errors"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
)

type lanMember struct{ Device, Address string }
type lanRequest struct {
	Device, Platform string
	Port             int
}
type lanReply struct {
	Folder, Controller string
	Bytes              int64
	Port               int
	Peers              []lanMember
}
type lanArchive struct {
	share   internetShare
	members map[string]lanMember
}

func (p *preshare) setLAN(s internetShare, peers []lanMember) error {
	if p.lan == nil {
		p.lan = map[string]internetShare{}
		p.addresses = map[string]string{}
	}
	changed := false
	s.Devices = nil
	for _, peer := range peers {
		if peer.Device == p.id {
			continue
		}
		if !validDevice(peer.Device) {
			return errors.New("Ungültige Geräte-ID im LAN")
		}
		u, err := url.Parse(peer.Address)
		if err != nil || u.Scheme != "tcp" || u.Hostname() == "" || u.User != nil || u.Path != "" {
			return errors.New("Ungültige LAN-Adresse")
		}
		if _, err := strconv.ParseUint(u.Port(), 10, 16); err != nil {
			return err
		}
		if p.addresses[peer.Device] != peer.Address {
			p.addresses[peer.Device] = peer.Address
			changed = true
		}
		s.Devices = append(s.Devices, peer.Device)
	}
	slices.Sort(s.Devices)
	s.Devices = slices.Compact(s.Devices)
	if !changed && reflect.DeepEqual(p.lan[s.ID], s) && p.engine.app != nil && p.engine.lastErr == nil && p.engine.app.Error() == nil {
		return nil
	}
	p.lan[s.ID] = s
	return p.apply()
}

func (h *Host) registerLAN(w http.ResponseWriter, r *http.Request) {
	var in lanRequest
	if err := readBody(w, r, &in); err != nil {
		respond(w, nil, err)
		return
	}
	cred := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	h.mu.Lock()
	member := h.E.Credentials[cred] != ""
	h.mu.Unlock()
	if !member {
		http.Error(w, "Mitgliedschaft erforderlich", 403)
		return
	}
	if !validDevice(in.Device) || in.Port < 1024 || in.Port > 65535 || !slices.Contains([]string{"darwin", "linux", "windows"}, in.Platform) {
		respond(w, nil, errors.New("Ungültiges LAN-Gerät"))
		return
	}
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		respond(w, nil, err)
		return
	}
	p := h.transfer
	p.mu.Lock()
	defer p.mu.Unlock()
	if addr, _ := netip.ParseAddr(ip); p.overlay.Contains(addr) {
		respond(w, nil, errors.New("Im virtuellen LAN die Spiele über Syncthing vorab laden"))
		return
	}
	if err = p.identity(); err != nil {
		respond(w, nil, err)
		return
	}
	archive := h.archives[in.Platform]
	if archive == nil {
		s, err := p.snapshot(h, in.Platform)
		if err != nil {
			respond(w, nil, err)
			return
		}
		archive = &lanArchive{s, map[string]lanMember{}}
		h.archives[in.Platform] = archive
	}
	archive.members[cred] = lanMember{in.Device, "tcp://" + net.JoinHostPort(ip, strconv.Itoa(in.Port))}
	reply := lanReply{Folder: archive.share.ID, Bytes: archive.share.Bytes, Controller: p.id, Port: p.engine.port}
	for _, peer := range archive.members {
		if peer.Device != p.id {
			reply.Peers = append(reply.Peers, peer)
		}
	}
	err = p.setLAN(archive.share, reply.Peers)
	// Distribution node membership on the controller is managed separately so removing a
	// pairing takes effect immediately, even when no player is polling.
	for _, n := range p.settings.Nodes {
		if n.Share.ID == reply.Folder && n.Address != "" {
			reply.Peers = append(reply.Peers, lanMember{n.Device, n.Address})
		}
	}
	respond(w, reply, err)
}

func (c *Client) connectLAN(l Link, platform string, games []Card) error {
	p := c.internet
	p.mu.Lock()
	err := p.identity()
	req := lanRequest{p.id, platform, p.engine.port}
	p.mu.Unlock()
	if err != nil {
		return err
	}
	var reply lanReply
	if isRemote(l.Host) {
		if c.remotePaired == l.Host {
			return nil
		}
		if err = call("POST", l.Host+"/sync/internet", l.Credential, req, &reply); err != nil {
			return err
		}
		if !validID(reply.Folder) || !validDevice(reply.Controller) || reply.Bytes <= 0 {
			return errors.New("Ungültiges LAN-Archiv")
		}
		p.mu.Lock()
		defer p.mu.Unlock()
		share := internetShare{ID: reply.Folder, Bytes: reply.Bytes, Mode: "receiveonly"}
		if err = c.seedLocalBlocks(p.folder(share), games); err != nil {
			return err
		}
		if err = p.pair(share, reply.Controller); err != nil {
			return err
		}
		c.remotePaired = l.Host
		c.activeFolder = share.ID
		return nil
	}
	c.remotePaired = ""

	if err = call("POST", l.Host+"/sync/lan", l.Credential, req, &reply); err != nil {
		return err
	}
	if !validID(reply.Folder) || !validDevice(reply.Controller) || reply.Port < 1024 || reply.Port > 65535 || reply.Bytes <= 0 {
		return errors.New("Ungültiges LAN-Archiv")
	}
	if reply.Controller == req.Device {
		return nil
	}
	host, err := url.Parse(l.Host)
	if err != nil {
		return err
	}
	peers := append(reply.Peers, lanMember{reply.Controller, "tcp://" + net.JoinHostPort(host.Hostname(), strconv.Itoa(reply.Port))})
	p.mu.Lock()
	defer p.mu.Unlock()
	share := internetShare{ID: reply.Folder, Bytes: reply.Bytes, Mode: "receiveonly"}
	if _, exists := p.lan[share.ID]; !exists {
		if err := c.seedLocalBlocks(p.folder(share), games); err != nil {
			return err
		}
	}
	c.activeFolder = share.ID
	return p.setLAN(share, peers)
}

// Seed the new transfer folder from the verified cache of previous client versions.
// Only hashes in this platform's event manifest can enter the shared folder.
func (c *Client) seedLocalBlocks(dir string, games []Card) error {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	seen := map[string]bool{}
	var ids []string
	for _, game := range games {
		parts := layers(game.Packages["local"])
		if game.Mods != nil {
			parts = append(parts, *game.Mods)
		}
		for _, part := range parts {
			for _, id := range part.Chunks {
				if !validID(id) {
					return errors.New("Ungültige Block-ID")
				}
				if !seen[id] {
					seen[id] = true
					ids = append(ids, id)
				}
			}
		}
	}
	cache := c.blocksDir()
	return forBlocks(ids, func(id string) error {
		dst := filepath.Join(dir, id)
		if _, err := os.Lstat(dst); err == nil {
			return nil
		}
		buf := downloadBuffers.Get().(*[]byte)
		defer downloadBuffers.Put(buf)
		_, err := copyVerifiedBlock(filepath.Join(cache, id), dst, id, *buf)
		return err
	})
}
