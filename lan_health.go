package main

import (
	"errors"
	"net"
	"net/netip"
	"os"
	"strings"
	"time"
)

// A saved key only records pairing. Check that the broker accepts this owner
// and helper version without creating a device or asking for elevation.
func (o *overlay) checkService() bool {
	_, err := os.Stat(serviceKey())
	if os.IsNotExist(err) {
		o.serviceChecked = time.Time{}
		o.serviceIssue = ""
		return false
	}
	if time.Since(o.serviceChecked) < 12*time.Second {
		return true
	}
	o.serviceChecked = time.Now()
	o.serviceIssue = ""
	if err := probeService(); err != nil && !(o.conn != nil && errors.Is(err, errBrokerBusy)) {
		o.serviceIssue = err.Error()
	}
	return true
}

func adapterPresent(address string) bool {
	if address == "" {
		return true
	}
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return false
	}
	for _, a := range addrs {
		if p, e := netip.ParsePrefix(a.String()); e == nil && p.Addr().Unmap().String() == address {
			return true
		}
	}
	return false
}

// A peer can be absent while the adapter is healthy. Allow a short grace
// period for local link changes, but never advertise a dead session.
func (o *overlay) checkSession(p *preshare) {
	err := o.refresh()
	if err == nil && o.state.Running && adapterPresent(o.current.Address) {
		o.missingSince = time.Time{}
		for _, g := range o.state.Guests {
			if l := o.links[g.ID]; l != nil && g.Expires <= time.Now().Unix() {
				l.close()
				delete(o.links, g.ID)
			}
		}
		if l := o.links["controller"]; l != nil {
			for _, peer := range o.state.Peers {
				if peer.IP == o.state.Controller && (!peer.Direct || !l.failed.Load()) {
					o.waiting = time.Time{}
					return
				}
			}
			if o.waiting.IsZero() {
				o.waiting = time.Now()
			}
			if l.failed.Load() || time.Since(o.waiting) > time.Minute {
				_ = o.stop(p)
				o.state.Error = errDirect.Error()
			}
		}
		return
	}
	if err == nil {
		err = errors.New("Virtueller Adapter nicht verfügbar. Bitte erneut verbinden.")
	}
	if o.conn != nil {
		if o.missingSince.IsZero() {
			o.missingSince = time.Now()
		}
		if time.Since(o.missingSince) < 6*time.Second {
			o.state.Error = err.Error()
			return
		}
	}
	o.close()
	_ = p.excludeOverlay(netip.Prefix{})
	o.state.Error = err.Error()
}

var sharedIPv4 = netip.MustParsePrefix("100.64.0.0/10")

func internetEndpoint(endpoint string) bool {
	if !validEndpoint(endpoint) {
		return false
	}
	h, _, _ := net.SplitHostPort(endpoint)
	a, err := netip.ParseAddr(h)
	if err != nil {
		return !strings.HasSuffix(strings.ToLower(h), ".local")
	}
	a = a.Unmap()
	return a.IsGlobalUnicast() && !a.IsPrivate() && !sharedIPv4.Contains(a)
}
