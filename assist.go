package main

// A connected participant forwards opaque datagrams only for an invitation
// assigned by their authenticated controller. The volunteer gets a separate
// forwarding capability, never the invitation secret or game credentials.
import (
	"crypto/cipher"
	"crypto/sha256"
	"encoding/binary"
	"net/netip"
	"time"

	"golang.org/x/crypto/chacha20poly1305"
)

const assistHeader = "ZR-FWD1"

type assistKey [32]byte

func (k assistKey) id() [8]byte {
	digest := sha256.Sum256(k[:])
	return [8]byte(digest[:8])
}
func (k assistKey) aead() cipher.AEAD {
	a, _ := chacha20poly1305.NewX(k[:])
	return a
}
func (k assistKey) seal(payload []byte) []byte {
	nonce := randomBytes(24)
	id := k.id()
	hdr := append([]byte(assistHeader), id[:]...)
	b := append(hdr, nonce...)
	return k.aead().Seal(b, nonce, payload, hdr)
}
func (k assistKey) open(b []byte) ([]byte, bool) {
	const n = len(assistHeader) + 8
	if len(b) < n+24 {
		return nil, false
	}
	data, err := k.aead().Open(nil, b[n:n+24], b[n+24:], b[:n])
	return data, err == nil
}

type forwardGrant struct {
	key       assistKey
	addr      netip.AddrPort
	until     time.Time
	verified  bool
	nextProbe time.Time
	challenge [16]byte
}

func (l *directLink) viaParticipant(dst netip.AddrPort, b []byte) {
	if l.parent != nil {
		parent := l.parent
		r := parent.route.Load()
		if r == nil || r.Kind != "direct" || parent.failed.Load() {
			return
		}
		// Only an authenticated heartbeat may create or refresh a binding.
		if !dst.IsValid() || !dst.Addr().Is4() {
			return
		}
		a := dst.Addr().As4()
		msg := append([]byte{}, l.capability[:]...)
		msg = append(msg, a[:]...)
		msg = binary.BigEndian.AppendUint16(msg, dst.Port())
		r.send(parent.control.seal(append(msg, b...)))
	} else if l.buddy.IsValid() {
		l.wire.WriteToUDPAddrPort(l.capability.seal(b), l.buddy)
	}
}

func (l *directLink) forward(src netip.AddrPort, b []byte, host bool, grants map[[8]byte]*forwardGrant) ([]byte, bool) {
	if len(b) < len(assistHeader)+8 {
		return nil, false
	}
	id := [8]byte(b[len(assistHeader):])
	r := l.route.Load()
	if r != nil && r.Kind == "direct" && r.addr == src && id == l.control.id() {
		msg, ok := l.control.open(b)
		if !ok || len(msg) <= 38 {
			return nil, false
		}
		key := assistKey(msg[:32])
		body := msg[38:]
		if host {
			if c, ok := l.children.Load(key); ok {
				child := c.(*directLink)
				select {
				case child.in <- wirePacket{path: 1, data: body}:
				default:
				}
			}
			return nil, false
		}
		addr := netip.AddrPortFrom(netip.AddrFrom4([4]byte(msg[32:36])), binary.BigEndian.Uint16(msg[36:38]))
		if !l.skipDirectory && !internetEndpoint(addr.String()) {
			return nil, false
		}
		short := key.id()
		grant := grants[short]
		if grant == nil {
			if len(grants) >= 32 || !isProbe(body) {
				return nil, false
			}
			grant = &forwardGrant{key: key, addr: addr}
			grants[short] = grant
		}
		if isProbe(body) {
			grant.until = time.Now().Add(10 * time.Second)
		}
		if !grant.verified {
			// Prove return reachability before forwarding application data. A
			// controller can only trigger small, rate-limited challenges.
			if isProbe(body) && time.Now().After(grant.nextProbe) {
				grant.nextProbe = time.Now().Add(time.Second)
				grant.challenge = [16]byte(randomBytes(16))
				l.wire.WriteToUDPAddrPort(key.seal(grant.challenge[:]), grant.addr)
			}
		} else if time.Now().Before(grant.until) {
			l.wire.WriteToUDPAddrPort(key.seal(body), grant.addr)
		}
		return nil, false
	}
	if !host && l.buddy.IsValid() && id == l.capability.id() && src == l.buddy {
		data, ok := l.capability.open(b)
		if ok && len(data) == 16 {
			l.wire.WriteToUDPAddrPort(l.capability.seal(append([]byte{1}, data...)), src)
			return nil, false
		}
		return data, ok
	}
	if grant := grants[id]; !host && grant != nil && time.Now().Before(grant.until) && r != nil && r.Kind == "direct" {
		body, ok := grant.key.open(b)
		if ok {
			if !grant.verified {
				if isProbe(body) && src != grant.addr && (l.skipDirectory || internetEndpoint(src.String())) {
					grant.addr = src
					grant.challenge = [16]byte(randomBytes(16))
				} else if src == grant.addr && len(body) == 17 && body[0] == 1 && [16]byte(body[1:]) == grant.challenge {
					grant.verified = true
				}
				return nil, false
			}
			if src != grant.addr || len(body) == 17 {
				return nil, false
			}
			msg := make([]byte, 38, 38+len(body))
			copy(msg, grant.key[:])
			r.send(l.control.seal(append(msg, body...)))
		}
	}
	return nil, false
}
