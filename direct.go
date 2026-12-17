package main

// Each invitation uses one UDP socket for both STUN and peer traffic.
// A loopback socket hands the already encrypted datagrams to EasyTier. The
// discovery service only ever sees a single encrypted guest address.
import (
	"context"
	"errors"
	"net"
	"net/netip"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ccding/go-stun/stun"
)

type directLink struct {
	skipDirectory       bool
	in                  chan wirePacket
	localPeer           atomic.Pointer[netip.AddrPort]
	route               atomic.Pointer[linkRoute]
	public              bool
	policy              *atomic.Bool
	parent              *directLink
	buddy               netip.AddrPort
	control, capability assistKey
	children            sync.Map
	wire, local         *net.UDPConn
	external            netip.AddrPort
	stun                netip.AddrPort
	stop                context.CancelFunc
	ready, failed       atomic.Bool
}

func openDirect() (*directLink, error) {
	// Give each provider its own socket. Keep the successful socket so that
	// the candidate still describes our outbound packets after discovery.
	type result struct {
		conn             *net.UDPConn
		external, server netip.AddrPort
	}
	results := make(chan result)
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	for _, server := range []string{"stun.cloudflare.com:3478", "stun.l.google.com:19302"} {
		go func() {
			dest, err := net.ResolveUDPAddr("udp4", server)
			if err != nil {
				return
			}
			c, err := net.ListenUDP("udp4", nil)
			if err != nil {
				return
			}
			stop := context.AfterFunc(ctx, func() { c.Close() })
			client := stun.NewClientWithConnection(c)
			client.SetServerAddr(dest.String())
			addr, err := client.Keepalive()
			if !stop() {
				return
			}
			if err == nil && addr != nil {
				external, e := netip.ParseAddrPort(addr.TransportAddr())
				if e == nil && external.Addr().Is4() && internetEndpoint(external.String()) {
					_ = c.SetDeadline(time.Time{})
					select {
					case results <- result{c, external, dest.AddrPort()}:
						return
					case <-ctx.Done():
					}
				}
			}
			c.Close()
		}()
	}
	select {
	case r := <-results:
		local, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
		if err != nil {
			r.conn.Close()
			return nil, err
		}
		return &directLink{wire: r.conn, local: local, external: r.external, stun: r.server}, nil
	case <-ctx.Done():
		return nil, errors.New("STUN nicht erreichbar. Ausgehendes UDP prüfen oder lokal verbinden.")
	}
}

func (l *directLink) close() {
	if l.stop != nil {
		l.stop()
	}
	l.local.Close()
	l.wire.Close()
}

func (l *directLink) start(key string, target netip.AddrPort, hostPort int) {
	ctx, stop := context.WithCancel(context.Background())
	l.stop = stop
	l.in = make(chan wirePacket, 256)
	l.control = assistKey(introKey(key, "assist/control"))
	l.capability = assistKey(introKey(key, "assist/forward"))
	go l.run(ctx, key, target, hostPort)
}

func (l *directLink) publicAllowed() bool { return l.public && (l.policy == nil || !l.policy.Load()) }
func (l *directLink) delay(d time.Duration) time.Duration {
	if !l.external.IsValid() {
		return 0
	}
	return d
}
func (l *directLink) readWire(ctx context.Context) {
	var b [2304]byte
	for {
		n, src, e := l.wire.ReadFromUDPAddrPort(b[:])
		if e != nil {
			return
		}
		select {
		case l.in <- wirePacket{src: src, data: append([]byte(nil), b[:n]...)}:
		case <-ctx.Done():
			return
		}
	}
}
func (l *directLink) sendLocal(hostPort int) {
	if hostPort != 0 {
		addr := netip.AddrPortFrom(netip.MustParseAddr("127.0.0.1"), uint16(hostPort))
		l.localPeer.Store(&addr)
	}
	var buf [2048]byte
	for {
		n, src, e := l.local.ReadFromUDPAddrPort(buf[:])
		if e != nil {
			return
		}
		if !src.Addr().IsLoopback() {
			continue
		}
		if prev := l.localPeer.Load(); prev == nil || *prev != src {
			if hostPort != 0 {
				continue
			}
			l.localPeer.Store(&src)
		}
		if r := l.route.Load(); r != nil {
			r.send(buf[:n])
		}
	}
}

func (l *directLink) discover(ctx context.Context, key string, host bool, candidates chan<- netip.AddrPort) {
	i := newIntroduction(key)
	var data []byte
	if !host {
		if !l.external.IsValid() {
			return
		}
		// A full-cone NAT can finish the handshake without a directory write.
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Second):
		}
		var err error
		data, err = i.encode(l.external, time.Now())
		if err != nil {
			return
		}
	}
	for attempt := 0; ctx.Err() == nil; attempt++ {
		addr, err := i.exchange(ctx, directories[attempt%len(directories)], data)
		if err == nil {
			if host {
				candidates <- addr
			}
			return
		}
		if !host && attempt >= 3 {
			return
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(4 * time.Second):
		}
	}
}
