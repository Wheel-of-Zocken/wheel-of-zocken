package main

// Each invitation uses one UDP socket for both STUN and peer traffic.
// A loopback socket hands the already encrypted datagrams to EasyTier. The
// discovery service only ever sees a single encrypted guest address.
import (
	"bytes"
	"context"
	"crypto/hmac"
	"encoding/binary"
	"errors"
	"net"
	"net/netip"
	"sync/atomic"
	"time"

	"github.com/ccding/go-stun/stun"
)

type directLink struct {
	skipDirectory bool
	wire, local   *net.UDPConn
	external      netip.AddrPort
	stun          netip.AddrPort
	stop          context.CancelFunc
	ready, failed atomic.Bool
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
	go l.run(ctx, key, target, hostPort)
}

func (l *directLink) run(ctx context.Context, key string, target netip.AddrPort, hostPort int) {
	defer l.close()
	host := hostPort != 0
	timeout := introWindow
	if !host {
		timeout = 45 * time.Second
	}
	intro, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	candidates := make(chan netip.AddrPort, 1)
	if !l.skipDirectory {
		go l.discover(intro, key, host, candidates)
	}
	mine, theirs := "guest", "host"
	if host {
		mine, theirs = theirs, mine
	}
	hello := introKey(key, mine+"/hello")
	ack := introKey(key, mine+"/ack")
	expectHello := introKey(key, theirs+"/hello")
	expectAck := introKey(key, theirs+"/ack")
	var buf [2048]byte
	var next time.Time
	refresh := time.Now().Add(12 * time.Second)
	for {
		if intro.Err() != nil {
			l.failed.Store(ctx.Err() == nil)
			return
		}
		select {
		case addr := <-candidates:
			target = addr
		default:
		}
		now := time.Now()
		if target.IsValid() && now.After(next) {
			_, _ = l.wire.WriteToUDPAddrPort(hello, target)
			next = now.Add(500 * time.Millisecond)
		}
		if l.stun.IsValid() && now.After(refresh) {
			// RFC 8489 binding request keeps the mapping alive while the invitation
			// is being copied. Stop contacting STUN once the direct path is up.
			request := make([]byte, 20)
			request[1] = 1
			binary.BigEndian.PutUint32(request[4:], 0x2112a442)
			copy(request[8:], randomBytes(12))
			_, _ = l.wire.WriteToUDPAddrPort(request, l.stun)
			refresh = now.Add(12 * time.Second)
		}
		_ = l.wire.SetReadDeadline(now.Add(250 * time.Millisecond))
		n, src, err := l.wire.ReadFromUDPAddrPort(buf[:])
		if err != nil {
			if intro.Err() != nil || ctx.Err() != nil {
				continue
			}
			if e, ok := err.(net.Error); ok && e.Timeout() {
				continue
			}
			l.failed.Store(true)
			return
		}
		if hmac.Equal(buf[:n], expectHello) {
			_, _ = l.wire.WriteToUDPAddrPort(ack, src)
			target = src
		} else if src == target && hmac.Equal(buf[:n], expectAck) {
			break
		}
	}
	cancel()
	_ = l.wire.SetReadDeadline(time.Time{})
	l.ready.Store(true)
	var localPeer atomic.Pointer[netip.AddrPort]
	if host {
		addr := netip.AddrPortFrom(netip.MustParseAddr("127.0.0.1"), uint16(hostPort))
		localPeer.Store(&addr)
	}
	go func() {
		var data [2048]byte
		for {
			n, src, e := l.local.ReadFromUDPAddrPort(data[:])
			if e != nil {
				return
			}
			if !src.Addr().IsLoopback() {
				continue
			}
			if host && src != *localPeer.Load() {
				continue
			}
			if !host {
				if prev := localPeer.Load(); prev == nil || *prev != src {
					localPeer.Store(&src)
				}
			}
			_, _ = l.wire.WriteToUDPAddrPort(data[:n], target)
		}
	}()
	for {
		n, src, e := l.wire.ReadFromUDPAddrPort(buf[:])
		if e != nil {
			if ctx.Err() == nil {
				l.failed.Store(true)
			}
			return
		}
		if src != target {
			continue
		}
		if bytes.Equal(buf[:n], expectHello) {
			_, _ = l.wire.WriteToUDPAddrPort(ack, src)
			continue
		}
		if dst := localPeer.Load(); dst != nil && !bytes.Equal(buf[:n], expectAck) {
			_, _ = l.local.WriteToUDPAddrPort(buf[:n], *dst)
		}
	}
}

func (l *directLink) discover(ctx context.Context, key string, host bool, candidates chan<- netip.AddrPort) {
	i := newIntroduction(key)
	var data []byte
	if !host {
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
