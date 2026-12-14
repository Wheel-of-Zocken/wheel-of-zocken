package main

import (
	"context"
	"encoding/json"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"sort"
	"strconv"
	"time"

	"github.com/libp2p/zeroconf/v2"
)

const service = "_woz._tcp"

type Controller struct{ ID, Name, Address string }

func announce(ctx context.Context) {
	go announceBroadcast(ctx)
	name, _ := os.Hostname()
	s, e := zeroconf.Register("Wheel of Zocken - "+name, service, "local.", 47831, []string{"version=1"}, nil)
	if e != nil {
		log.Printf("mDNS: %v", e)
		return
	}
	defer s.Shutdown()
	<-ctx.Done()
}
func browseMDNS(ctx context.Context) []string {
	entries := make(chan *zeroconf.ServiceEntry)
	done := make(chan struct{})
	go func() { defer close(done); _ = zeroconf.Browse(ctx, service, "local.", entries) }()
	var found []string
	for {
		select {
		case <-done:
			return found
		case item, ok := <-entries:
			if !ok {
				return found
			}
			for _, ip := range append(item.AddrIPv4, item.AddrIPv6...) {
				if !ip.IsLinkLocalUnicast() {
					found = append(found, net.JoinHostPort(ip.String(), strconv.Itoa(item.Port)))
				}
			}
		}
	}
}
func discover() []Controller {
	ctx, cancel := context.WithTimeout(context.Background(), 1500*time.Millisecond)
	defer cancel()
	broadcast := make(chan []string, 1)
	go func() { broadcast <- browseBroadcast() }()
	addresses := browseMDNS(ctx)
	for _, ip := range <-broadcast {
		addresses = append(addresses, net.JoinHostPort(ip, port))
	}
	client := http.Client{Timeout: 500 * time.Millisecond, CheckRedirect: httpc.CheckRedirect}
	seen := map[string]bool{}
	events := map[string]Controller{}
	// Verify reachability before offering a multi-homed controller to players.
	for _, addr := range addresses {
		if seen[addr] {
			continue
		}
		seen[addr] = true
		r, e := client.Get("http://" + addr + "/identify")
		if e != nil {
			continue
		}
		var event Controller
		e = json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&event)
		r.Body.Close()
		if e == nil && len(event.ID) == 48 && event.Name != "" {
			if _, ok := events[event.ID]; !ok {
				event.Address = addr
				events[event.ID] = event
			}
		}
	}
	list := make([]Controller, 0, len(events))
	for _, event := range events {
		list = append(list, event)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Name < list[j].Name })
	return list
}
