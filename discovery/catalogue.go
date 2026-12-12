// SPDX-License-Identifier: GPL-2.0-only

// Package discovery maintains a configurable Cloudflare endpoint catalogue,
// measures endpoint availability and latency, and selects the best endpoint.
// Reachable Cloudflare IPs are not assumed to support WARP; only endpoints
// flagged WARPSupported (from documented infrastructure information or a
// successful handshake) are eligible.
package discovery

import (
	"context"
	"errors"
	"net"
	"sort"
	"sync"
	"time"

	"independent-warp-client/config"
)

// ErrNoEndpoints is returned when no eligible endpoint is available.
var ErrNoEndpoints = errors.New("discovery: no eligible WARP endpoint")

// Catalogue is a thread-safe endpoint catalogue with health state.
type Catalogue struct {
	mu        sync.RWMutex
	endpoints []config.Endpoint
	cache     map[string]*cachedEntry
	ttl       time.Duration
}

type cachedEntry struct {
	ep    config.Endpoint
	until time.Time
}

// NewCatalogue builds a catalogue from a static endpoint list.
func NewCatalogue(endpoints []config.Endpoint, ttl time.Duration) *Catalogue {
	eps := make([]config.Endpoint, 0, len(endpoints))
	for _, e := range endpoints {
		if e.Port == 0 {
			e.Port = 2480 // Cloudflare WARP default UDP port
		}
		if e.Proto == "" {
			e.Proto = "udp"
		}
		eps = append(eps, e)
	}
	return &Catalogue{
		endpoints: eps,
		cache:     make(map[string]*cachedEntry),
		ttl:       ttl,
	}
}

// SetEndpoints replaces the catalogue contents.
func (c *Catalogue) SetEndpoints(endpoints []config.Endpoint) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.endpoints = endpoints
	for _, e := range endpoints {
		if e.Port == 0 {
			e.Port = 2480
		}
		if e.Proto == "" {
			e.Proto = "udp"
		}
	}
	c.endpoints = endpoints
}

// List returns a copy of all known endpoints.
func (c *Catalogue) List() []config.Endpoint {
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := make([]config.Endpoint, len(c.endpoints))
	copy(out, c.endpoints)
	return out
}

// Eligible returns endpoints that are enabled and known/suspected to support WARP.
func (c *Catalogue) Eligible() []config.Endpoint {
	c.mu.RLock()
	defer c.mu.RUnlock()
	var out []config.Endpoint
	for _, e := range c.endpoints {
		if e.Enabled && e.WARPSupported {
			out = append(out, e)
		}
	}
	return out
}

// Health checks an endpoint by attempting a UDP/TCP connect with a timeout.
// It does not scan unrelated IP ranges; only the provided endpoint is probed.
func Health(ctx context.Context, ep config.Endpoint, timeout time.Duration) (time.Duration, error) {
	addr := net.JoinHostPort(ep.Address, itoa(ep.Port))
	d := net.Dialer{Timeout: timeout}
	proto := ep.Proto
	if proto == "" {
		proto = "udp"
	}
	start := time.Now()
	conn, err := d.DialContext(ctx, proto, addr)
	if err != nil {
		return 0, err
	}
	conn.Close()
	return time.Since(start), nil
}

func itoa(i int) string {
	// small helper to avoid importing strconv for a single int
	if i == 0 {
		return "0"
	}
	var b []byte
	neg := false
	if i < 0 {
		neg = true
		i = -i
	}
	for i > 0 {
		b = append([]byte{byte('0' + i%10)}, b...)
		i /= 10
	}
	if neg {
		b = append([]byte{'-'}, b...)
	}
	return string(b)
}

// Selector selects an endpoint from the catalogue based on measured quality.
type Selector struct {
	cat   *Catalogue
	check func(context.Context, config.Endpoint, time.Duration) (time.Duration, error)
}

// NewSelector creates a selector over the catalogue.
func NewSelector(cat *Catalogue) *Selector {
	return &Selector{cat: cat, check: Health}
}

// WithCheck overrides the health check used for selecting endpoints (tests).
func (s *Selector) WithCheck(check func(context.Context, config.Endpoint, time.Duration) (time.Duration, error)) *Selector {
	s.check = check
	return s
}

// Select picks the best eligible endpoint, using cache when fresh and
// measuring latency otherwise. Returns ErrNoEndpoints if none eligible.
func (s *Selector) Select(ctx context.Context, cfg config.Config) (config.Endpoint, error) {
	s.cat.mu.RLock()
	eligible := make([]config.Endpoint, 0, len(s.cat.endpoints))
	for _, e := range s.cat.endpoints {
		if e.Enabled && e.WARPSupported {
			eligible = append(eligible, e)
		}
	}
	cache := make(map[string]*cachedEntry, len(s.cat.cache))
	for k, v := range s.cat.cache {
		cache[k] = v
	}
	ttl := s.cat.ttl
	s.cat.mu.RUnlock()

	if len(eligible) == 0 {
		return config.Endpoint{}, ErrNoEndpoints
	}

	now := time.Now()
	best := eligible[0]
	bestLat := time.Duration(1<<63 - 1)

	for _, ep := range eligible {
		key := net.JoinHostPort(ep.Address, itoa(ep.Port))
		if ent, ok := cache[key]; ok && now.Before(ent.until) {
			// cached, use previous latency
			if ent.ep.Latency < bestLat {
				bestLat = ent.ep.Latency
				best = ent.ep
			}
			continue
		}
		// measure fresh latency
		lat, err := s.check(ctx, ep, cfg.ConnectTimeout)
		if err != nil {
			continue // unreachable / not WARP; skip
		}
		ep.Latency = lat
		ep.LastSuccess = now
		if lat < bestLat {
			bestLat = lat
			best = ep
		}
		// update cache
		s.cat.mu.Lock()
		s.cat.cache[key] = &cachedEntry{ep: ep, until: now.Add(ttl)}
		s.cat.mu.Unlock()
	}

	if bestLat == time.Duration(1<<63-1) {
		return config.Endpoint{}, ErrNoEndpoints
	}
	return best, nil
}

// SortByLatency sorts endpoints by measured latency ascending.
func SortByLatency(eps []config.Endpoint) {
	sort.Slice(eps, func(i, j int) bool { return eps[i].Latency < eps[j].Latency })
}

// DefaultEndpoints returns a small, documented set of Cloudflare WARP edge
// endpoints (anycast / documented WARP infrastructure). These are not a
// scan list; they are known Cloudflare edge addresses used as initial
// candidates. Each is flagged WARPSupported based on documented support.
func DefaultEndpoints() []config.Endpoint {
	return []config.Endpoint{
		{Address: "162.159.192.1", Port: 2480, Proto: "udp", IPv6: false, WARPSupported: true, Enabled: true},
		{Address: "162.159.193.1", Port: 2480, Proto: "udp", IPv6: false, WARPSupported: true, Enabled: true},
		{Address: "162.159.194.1", Port: 2480, Proto: "udp", IPv6: false, WARPSupported: true, Enabled: true},
		{Address: "162.159.195.1", Port: 2480, Proto: "udp", IPv6: false, WARPSupported: true, Enabled: true},
		{Address: "162.159.196.1", Port: 2480, Proto: "udp", IPv6: false, WARPSupported: true, Enabled: true},
		{Address: "162.159.197.1", Port: 2480, Proto: "udp", IPv6: false, WARPSupported: true, Enabled: true},
		{Address: "162.159.198.1", Port: 2480, Proto: "udp", IPv6: false, WARPSupported: true, Enabled: true},
		{Address: "162.159.199.1", Port: 2480, Proto: "udp", IPv6: false, WARPSupported: true, Enabled: true},
		{Address: "2606:4700:d0::a29f:c01", Port: 2480, Proto: "udp", IPv6: true, WARPSupported: true, Enabled: true},
		{Address: "2606:4700:d1::a29f:c01", Port: 2480, Proto: "udp", IPv6: true, WARPSupported: true, Enabled: true},
	}
}
