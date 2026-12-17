package main

// Minimal iroh-relay-v2 datagrams over WSS, following iroh-relay 1.7
// protos/{common,handshake,relay}.rs. No endpoint discovery or file sharing.
import (
	"bytes"
	"context"
	"crypto/ed25519"
	"errors"
	"sync/atomic"
	"time"

	"github.com/zeebo/blake3"
	"golang.org/x/net/websocket"
)

var community = []string{"euc1-1.relay.n0.iroh.link", "use1-1.relay.n0.iroh.link", "usw1-1.relay.n0.iroh.link", "aps1-1.relay.n0.iroh.link"}

type relaySocket struct {
	*websocket.Conn
	peer    ed25519.PublicKey
	limited *atomic.Bool
}

func dialRelay(ctx context.Context, server, key, mine, theirs string) (*relaySocket, error) {
	cfg, err := websocket.NewConfig("wss://"+server+"/relay", "https://"+server)
	if err != nil {
		return nil, err
	}
	cfg.Protocol = []string{"iroh-relay-v2"}
	conn, err := cfg.DialContext(ctx)
	if err != nil {
		return nil, err
	}
	conn.MaxPayloadBytes = 65536
	ok := false
	defer func() {
		if !ok {
			conn.Close()
		}
	}()
	conn.SetDeadline(time.Now().Add(5 * time.Second))
	var b []byte
	if err = websocket.Message.Receive(conn, &b); err != nil {
		return nil, err
	}
	if len(b) != 17 || b[0] != 0 {
		return nil, errors.New("invalid iroh challenge")
	}
	priv := ed25519.NewKeyFromSeed(introKey(key, "iroh/"+server+"/"+mine))
	var msg [32]byte
	blake3.DeriveKey("iroh-relay handshake v1 challenge signature", b[1:], msg[:])
	auth := append([]byte{1}, priv.Public().(ed25519.PublicKey)...)
	auth = append(auth, 64)
	auth = append(auth, ed25519.Sign(priv, msg[:])...)
	if err = websocket.Message.Send(conn, auth); err != nil {
		return nil, err
	}
	if err = websocket.Message.Receive(conn, &b); err != nil {
		return nil, err
	}
	if !bytes.Equal(b, []byte{2}) {
		return nil, errors.New("iroh denied authentication")
	}
	conn.SetDeadline(time.Time{})
	ok = true
	peer := ed25519.NewKeyFromSeed(introKey(key, "iroh/"+server+"/"+theirs)).Public().(ed25519.PublicKey)
	return &relaySocket{Conn: conn, peer: peer}, nil
}
func (s *relaySocket) send(data []byte) error {
	frame := make([]byte, 34, 34+len(data))
	frame[0] = 4
	copy(frame[1:], s.peer)
	s.SetWriteDeadline(time.Now().Add(3 * time.Second))
	return websocket.Message.Send(s.Conn, append(frame, data...))
}
func (s *relaySocket) receive() ([]byte, error) {
	for {
		var b []byte
		s.SetReadDeadline(time.Now().Add(15 * time.Second))
		if e := websocket.Message.Receive(s.Conn, &b); e != nil {
			return nil, e
		}
		if len(b) == 2 && b[0] == 13 && s.limited != nil {
			s.limited.Store(b[1] == 2)
		} else if len(b) == 9 && b[0] == 9 {
			b[0] = 10
			if e := websocket.Message.Send(s.Conn, b); e != nil {
				return nil, e
			}
		} else if len(b) > 34 && b[0] == 6 && bytes.Equal(b[1:33], s.peer) {
			return b[34:], nil
		}
	}
}

// A bounded per-path queue keeps a slow relay from blocking local UDP or
// delaying the switch back to a direct connection.
func (l *directLink) publicWorker(ctx context.Context, index int, key, mine, theirs string, out <-chan []byte, limited *atomic.Bool) {
	server := community[index]
	for ctx.Err() == nil {
		dial, stop := context.WithTimeout(ctx, 6*time.Second)
		s, e := dialRelay(dial, server, key, mine, theirs)
		stop()
		if e == nil {
			limited.Store(false)
			s.limited = limited
			done := make(chan struct{})
			go func() {
				defer close(done)
				for {
					b, e := s.receive()
					if e != nil {
						return
					}
					if len(b) > 2304 {
						continue
					}
					select {
					case l.in <- wirePacket{path: index + 2, data: b}:
					case <-ctx.Done():
						return
					}
				}
			}()
		loop:
			for {
				select {
				case <-ctx.Done():
					break loop
				case <-done:
					break loop
				case b := <-out:
					if s.send(b) != nil {
						break loop
					}
				}
			}
			s.SetWriteDeadline(time.Now().Add(time.Second))
			s.Close()
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(4 * time.Second):
		}
	}
}
