package main

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/binary"
	"net/netip"
	"sync/atomic"
	"time"
)

type wirePacket struct {
	path int
	src  netip.AddrPort
	data []byte
}
type linkRoute struct {
	Kind    string
	MS      float64
	Region  string
	Limited bool
	addr    netip.AddrPort
	send    func([]byte)
}
type routeProbe struct {
	sent      time.Time
	last      time.Time
	challenge [8]byte
	ms        float64
}

const probeMagic = "ZR-HB1"

func isProbe(b []byte) bool {
	return len(b) == len(probeMagic)+1+8+16 && string(b[:len(probeMagic)]) == probeMagic
}
func heartbeat(secret []byte, path int, kind byte, nonce [8]byte) []byte {
	b := append([]byte(probeMagic), kind)
	b = append(b, nonce[:]...)
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte{byte(path)})
	mac.Write(b)
	return append(b, mac.Sum(nil)[:16]...)
}

// Run one route selector per invitation. Both the HTTP/3 and EasyTier
// endpoints keep the same loopback address while the outer path changes.
func (l *directLink) run(ctx context.Context, key string, target netip.AddrPort, hostPort int) {
	defer l.close()
	defer l.route.Store(nil)
	host := hostPort != 0
	timeout := introWindow
	mine, theirs := "host", "guest"
	if !host {
		timeout = 45 * time.Second
		mine, theirs = theirs, mine
	}
	tx, rx := introKey(key, "probe/"+mine), introKey(key, "probe/"+theirs)
	start := time.Now()
	deadline := start.Add(timeout)
	discovery, stop := context.WithDeadline(ctx, deadline)
	defer stop()
	candidates := make(chan netip.AddrPort, 1)
	if !l.skipDirectory && (host || l.external.IsValid()) {
		go l.discover(discovery, key, host, candidates)
	}
	if l.parent != nil {
		l.parent.children.Store(l.capability, l)
		defer l.parent.children.Delete(l.capability)
	}
	go l.readWire(ctx)
	go l.sendLocal(hostPort)
	grants := map[[8]byte]*forwardGrant{}
	probes := make([]routeProbe, len(community)+2)
	queues := make([]chan []byte, len(community))
	workers := make([]context.CancelFunc, len(community))
	limited := make([]*atomic.Bool, len(community))
	shutdown := func(i int) {
		if workers[i] != nil {
			workers[i]()
			workers[i] = nil
			queues[i] = nil
			probes[i+2] = routeProbe{}
		}
	}
	defer func() {
		for i := range workers {
			shutdown(i)
		}
	}()
	sender := func(path int, dst netip.AddrPort) func([]byte) {
		switch path {
		case 0:
			return func(b []byte) {
				if dst.IsValid() {
					l.wire.WriteToUDPAddrPort(b, dst)
				}
			}
		case 1:
			return func(b []byte) { l.viaParticipant(dst, b) }
		default:
			q := queues[path-2]
			return func(b []byte) {
				select {
				case q <- append([]byte(nil), b...):
				default:
				}
			}
		}
	}
	chosen := -1
	// Only the controller chooses a region. Independent RTT rankings can
	// disagree, especially when two regions have similar latency.
	preferred := -1
	var nextRefresh time.Time
	lost := start
	tick := time.NewTicker(250 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case addr := <-candidates:
			if !l.ready.Load() {
				target = addr
			}
		case p := <-l.in:
			b := p.data
			if p.path == 0 && len(b) >= len(assistHeader) && string(b[:len(assistHeader)]) == assistHeader {
				var ok bool
				if b, ok = l.forward(p.src, b, host, grants); !ok {
					continue
				}
				p.path = 1
			}
			if p.path >= 2 && (queues[p.path-2] == nil || !l.publicAllowed()) {
				continue
			}
			if isProbe(b) {
				kind := b[len(probeMagic)]
				nonce := [8]byte(b[len(probeMagic)+1:])
				if !hmac.Equal(b, heartbeat(rx, p.path, kind, nonce)) {
					continue
				}
				probe := &probes[p.path]
				if p.path == 0 {
					// A recorded hello alone may not redirect an established path.
					if kind == 1 && nonce == probe.challenge || time.Since(probe.last) > 5*time.Second {
						target = p.src
					}
				}
				if kind == 2 && p.path >= 2 && !host {
					preferred = p.path
				}
				if kind == 0 || kind == 2 {
					reply := target
					if p.path == 0 {
						reply = p.src
					}
					sender(p.path, reply)(heartbeat(tx, p.path, 1, nonce))
				} else if kind == 1 && nonce == probe.challenge && !probe.sent.IsZero() {
					probe.last = time.Now()
					probe.ms = float64(probe.last.Sub(probe.sent).Microseconds()) / 1000
					probe.challenge = [8]byte{}
				}
				continue
			}
			if p.path == 0 && p.src != target || time.Since(probes[p.path].last) > 6*time.Second {
				continue
			}
			if peer := l.localPeer.Load(); peer != nil {
				l.local.WriteToUDPAddrPort(b, *peer)
			}
		case now := <-tick.C:
			for id, g := range grants {
				if now.After(g.until) {
					delete(grants, id)
				}
			}
			if !l.ready.Load() && now.After(deadline) || l.ready.Load() && chosen < 0 && now.Sub(lost) > 40*time.Second {
				l.failed.Store(true)
				return
			}
			best := -1
			for i, p := range probes {
				if now.Sub(p.last) > 5*time.Second {
					continue
				}
				if i >= 2 && !l.publicAllowed() {
					continue
				}
				if best < 0 || p.ms < probes[best].ms {
					best = i
				}
				if i < 2 {
					break
				}
			}
			if best >= 2 && !host && preferred >= 2 && now.Sub(probes[preferred].last) < 5*time.Second {
				best = preferred
			}
			if best >= 2 && host && chosen >= 2 && now.Sub(lost) > 2*time.Second && now.Sub(probes[chosen].last) < 5*time.Second {
				best = chosen
			}
			if best >= 0 {
				if best != chosen {
					lost = now
				}
				r := &linkRoute{Kind: "direct", MS: probes[best].ms, addr: target, send: sender(best, target)}
				if best == 1 {
					r.Kind = "participant"
				} else if best >= 2 {
					r.Kind = "public"
					r.Region = community[best-2][:4]
					r.Limited = limited[best-2].Load()
				}
				l.route.Store(r)
				l.ready.Store(true)
				if best == 0 {
					stop()
				}
			} else {
				if chosen >= 0 {
					lost = now
				}
				l.route.Store(nil)
			}
			chosen = best
			if best != 0 && l.stun.IsValid() && now.After(nextRefresh) {
				request := make([]byte, 20)
				request[1] = 1
				binary.BigEndian.PutUint32(request[4:], 0x2112a442)
				copy(request[8:], randomBytes(12))
				l.wire.WriteToUDPAddrPort(request, l.stun)
				nextRefresh = now.Add(12 * time.Second)
			}
			// A controller waiting for someone to paste a code cannot start the
			// guest timeout. Keep public candidates open until the first reply.
			for i := range queues {
				if !l.publicAllowed() || best == 0 || best == 1 || best >= 2 && i != best-2 && (host || preferred == best) && now.Sub(lost) > 2*time.Second {
					shutdown(i)
					continue
				}
				if queues[i] == nil && now.Sub(lost) >= l.delay(8*time.Second) {
					var worker context.Context
					worker, workers[i] = context.WithCancel(ctx)
					queues[i] = make(chan []byte, 32)
					limited[i] = new(atomic.Bool)
					go l.publicWorker(worker, i, key, mine, theirs, queues[i], limited[i])
				}
			}
			for i := range probes {
				if i == 0 && !target.IsValid() || i == 1 && (best == 0 || l.parent == nil && !l.buddy.IsValid() || now.Sub(start) < l.delay(3*time.Second)) || i >= 2 && queues[i-2] == nil {
					continue
				}
				p := &probes[i]
				interval := 500 * time.Millisecond
				if best >= 0 {
					interval = 2 * time.Second
				}
				if now.Sub(p.sent) < interval {
					continue
				}
				p.sent = now
				p.challenge = [8]byte(randomBytes(8))
				kind := byte(0)
				if host && i == best && best >= 2 && now.Sub(lost) > 2*time.Second {
					kind = 2
				}
				sender(i, target)(heartbeat(tx, i, kind, p.challenge))
			}
		}
	}
}
