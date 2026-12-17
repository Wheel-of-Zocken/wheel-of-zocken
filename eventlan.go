package main

import (
	"crypto/ecdh"
	"crypto/rand"
	"errors"
	"time"

	"golang.org/x/crypto/nacl/box"
)

// A player's public key is registered with their first join. The existing
// HTTP event feed can then deliver invitations without exposing bearer codes.
type eventOffer struct {
	guest   string
	expires int64
	sealed  []byte
}

func (l *Link) publicKey() ([]byte, error) {
	if l.LANSecret == [32]byte{} {
		l.LANSecret = [32]byte(randomBytes(32))
	}
	key, err := ecdh.X25519().NewPrivateKey(l.LANSecret[:])
	if err != nil {
		return nil, err
	}
	return key.PublicKey().Bytes(), nil
}

func (l Link) invitation() (string, error) {
	var v View
	if l.ID == "" || l.LANSecret == [32]byte{} {
		return "", errors.New("Bitte erneut dem Event beitreten")
	}
	if err := call("GET", l.Host+"/event?lan="+l.ID, "", nil, &v); err != nil {
		return "", err
	}
	pub, err := l.publicKey()
	if err != nil {
		return "", err
	}
	raw, ok := box.OpenAnonymous(nil, v.LANOffer, (*[32]byte)(pub), &l.LANSecret)
	if !ok || v.ID != l.Event {
		return "", errors.New("Keine gültige Einladung für dieses Gerät")
	}
	return string(raw), nil
}

func (o *overlay) offer(player string) []byte {
	if v, ok := o.offers.Load(player); ok {
		f := v.(eventOffer)
		if f.expires > time.Now().Unix() {
			return f.sealed
		}
	}
	return nil
}

func (o *overlay) invitePlayer(h *Host, in overlayInput) error {
	if h == nil {
		return errors.New("Nur für die Regie")
	}
	h.mu.Lock()
	key := h.E.LANKeys[in.ID]
	// Infer the route only for automatic invitations. An explicit endpoint
	// also works when the controller has no discoverable LAN interface.
	if in.Endpoint == "" && !h.reports[in.ID].Remote {
		in.LocalOnly = true
	}
	in.Name = ""
	for _, player := range h.E.Players {
		if player.ID == in.ID {
			in.Name = player.Name
		}
	}
	h.mu.Unlock()
	if len(key) != 32 || in.Name == "" || o.offer(in.ID) != nil {
		return errors.New("Person bereits eingeladen oder Gerät nicht verfügbar")
	}
	code, err := o.invite(in)
	if err != nil {
		return err
	}
	sealed, err := box.SealAnonymous(nil, []byte(code), (*[32]byte)(key), rand.Reader)
	if err != nil {
		return err
	}
	g := o.state.Guests[len(o.state.Guests)-1]
	expires := g.Expires
	if o.links[g.ID] != nil {
		expires = time.Now().Add(introWindow).Unix()
	}
	o.offers.Store(in.ID, eventOffer{g.ID, expires, sealed})
	return nil
}

func (o *overlay) eligible(h *Host) []Player {
	if h == nil || !o.state.Hosting {
		return nil
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	var players []Player
	for _, p := range h.E.Players {
		if len(h.E.LANKeys[p.ID]) == 32 && o.offer(p.ID) == nil {
			players = append(players, p)
		}
	}
	return players
}
