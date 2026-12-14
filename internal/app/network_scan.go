package app

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/mehran9675/goplay/internal/cast"
	"github.com/mehran9675/goplay/internal/settings"
)

// scan looks for media servers for a while; they arrive through Post.
func (n *netMedia) scan() {
	a := n.u.a
	n.scanMu.Lock()
	if n.scanCancel != nil {
		n.scanCancel()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	n.scanCancel = cancel
	n.scanMu.Unlock()
	n.scanning = true
	n.scanGen++
	gen := n.scanGen
	n.servers, n.silent = nil, nil
	n.server, n.path, n.entries, n.err = nil, nil, nil, ""
	addrs := n.addresses()
	go func() {
		silent := cast.DiscoverMediaServers(ctx, addrs, func(s *cast.MediaServer) {
			a.Post(func() {
				if gen != n.scanGen || slices.ContainsFunc(n.servers, s.Same) {
					return
				}
				n.servers = append(n.servers, s)
				sortServers(n.servers)
			})
		})
		a.Post(func() {
			if gen != n.scanGen {
				return
			}
			// A scan stopped early didn't give the addresses their time.
			if ctx.Err() == context.DeadlineExceeded {
				n.silent = silent
			}
			n.scanning = false
		})
	}()
}

// addresses are the media server addresses saved in Settings.
func (n *netMedia) addresses() []string {
	var out []string
	for line := range strings.SplitSeq(n.u.a.settings.Get(settings.KeyMediaServers), "\n") {
		if line = strings.TrimSpace(line); line != "" {
			out = append(out, line)
		}
	}
	return out
}

// addAddress saves a media server's address and searches again.
func (n *netMedia) addAddress(addr string) {
	addr = strings.TrimSpace(addr)
	if addr == "" {
		return
	}
	addrs := n.addresses()
	for _, a := range addrs {
		if strings.EqualFold(a, addr) {
			n.addrInput.SetText("")
			n.scan()
			return
		}
	}
	st := n.u.a.settings
	st.Set(settings.KeyMediaServers, strings.Join(append(addrs, addr), "\n"))
	n.u.a.saveSettings()
	n.addrInput.SetText("")
	n.scan()
}

func (n *netMedia) stopScan() {
	n.scanMu.Lock()
	if n.scanCancel != nil {
		n.scanCancel()
		n.scanCancel = nil
	}
	n.scanMu.Unlock()
	n.scanning = false
}
