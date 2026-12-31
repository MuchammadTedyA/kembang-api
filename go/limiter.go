package main

import (
	"net"
	"net/http"
	"net/netip"
	"sync"
)

// limiter caps open streams, both in total and per visitor.
type limiter struct {
	total, perVisitor int

	mu    sync.Mutex
	open  int
	byKey map[string]int
}

func newLimiter(total, perVisitor int) *limiter {
	return &limiter{total: total, perVisitor: perVisitor, byKey: map[string]int{}}
}

// acquire reserves a stream. It returns 0, or the HTTP status to refuse with.
// Call release once for every acquire that returned 0.
func (l *limiter) acquire(key string) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.byKey[key] >= l.perVisitor {
		return http.StatusTooManyRequests
	}
	if l.open >= l.total {
		return http.StatusServiceUnavailable
	}
	l.open++
	l.byKey[key]++
	return 0
}

func (l *limiter) release(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.open--
	if l.byKey[key]--; l.byKey[key] == 0 {
		delete(l.byKey, key)
	}
}

// visitor identifies who sent a request. ipHeader names a header that the
// hosting proxy sets and visitors can't fake; empty means there is no proxy.
func visitor(r *http.Request, ipHeader string) string {
	raw := ""
	if ipHeader != "" {
		raw = r.Header.Get(ipHeader)
	}
	ip, err := netip.ParseAddr(raw)
	if err != nil {
		host, _, _ := net.SplitHostPort(r.RemoteAddr)
		if ip, err = netip.ParseAddr(host); err != nil {
			return r.RemoteAddr
		}
	}
	ip = ip.Unmap().WithZone("")
	if ip.Is6() {
		// One home connection gets a whole /64, so count it as one visitor.
		if network, err := ip.Prefix(64); err == nil {
			return network.String()
		}
	}
	return ip.String()
}
