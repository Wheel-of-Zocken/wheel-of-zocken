package main

import (
	"context"
	"net"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

// A matching rule is not proof of internet reachability. Keep listeners,
// firewall policy, router mapping, and the guest's end-to-end check separate.
type lanChecks struct {
	System, UDP, TCP string
	Event, Public    bool
	checked          time.Time
}

func inspectLAN(s overlayState) *lanChecks {
	d := &lanChecks{System: runtime.GOOS, Public: internetEndpoint(s.Mapped), checked: time.Now()}
	endpoint := s.Controller
	if s.Hosting {
		endpoint = s.Address
	} else {
		connected := false
		for _, p := range s.Peers {
			if p.IP == endpoint {
				connected = true
			}
		}
		if !connected {
			return d
		}
	}
	if adapterPresent(s.Address) {
		c, e := net.DialTimeout("tcp4", net.JoinHostPort(endpoint, port), 750*time.Millisecond)
		if e == nil {
			c.Close()
			d.Event = true
		}
	}
	if s.Hosting {
		ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
		defer cancel()
		inspectFirewall(ctx, d, s)
	}
	return d
}
func commandOutput(ctx context.Context, bin string, args ...string) string {
	data, err := exec.CommandContext(ctx, bin, args...).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(data))
}
func explicitRule(found bool) string {
	if found {
		return "rule"
	}
	return "missing"
}
