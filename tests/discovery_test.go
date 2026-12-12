// SPDX-License-Identifier: GPL-2.0-only

package tests

import (
	"context"
	"errors"
	"net"
	"testing"
	"time"

	"independent-warp-client/config"
	"independent-warp-client/discovery"
)

func TestDefaultEndpointsNonEmpty(t *testing.T) {
	eps := discovery.DefaultEndpoints()
	if len(eps) == 0 {
		t.Fatal("expected default endpoints")
	}
	for _, e := range eps {
		if !e.WARPSupported {
			t.Errorf("endpoint %s should be WARP supported", e.Address)
		}
		if e.Port == 0 {
			t.Errorf("endpoint %s should have a port", e.Address)
		}
		if e.Proto == "" {
			t.Errorf("endpoint %s should have a proto", e.Address)
		}
		// validate address parses
		if ip := net.ParseIP(e.Address); ip == nil {
			t.Errorf("endpoint %s is not a valid IP", e.Address)
		}
	}
}

func TestCatalogueEligibleFiltersUnsupported(t *testing.T) {
	cat := discovery.NewCatalogue([]config.Endpoint{
		{Address: "1.1.1.1", Port: 2480, Proto: "udp", WARPSupported: true, Enabled: true},
		{Address: "2.2.2.2", Port: 2480, Proto: "udp", WARPSupported: false, Enabled: true},
		{Address: "3.3.3.3", Port: 2480, Proto: "udp", WARPSupported: true, Enabled: false},
	}, time.Minute)
	eligible := cat.Eligible()
	if len(eligible) != 1 {
		t.Fatalf("expected 1 eligible endpoint, got %d", len(eligible))
	}
	if eligible[0].Address != "1.1.1.1" {
		t.Fatalf("unexpected eligible endpoint: %s", eligible[0].Address)
	}
}

func TestSelectorPicksLowestLatency(t *testing.T) {
	cat := discovery.NewCatalogue([]config.Endpoint{
		{Address: "1.1.1.1", Port: 2480, Proto: "udp", WARPSupported: true, Enabled: true},
		{Address: "2.2.2.2", Port: 2480, Proto: "udp", WARPSupported: true, Enabled: true},
		{Address: "3.3.3.3", Port: 2480, Proto: "udp", WARPSupported: true, Enabled: true},
	}, time.Minute)
	sel := discovery.NewSelector(cat).WithCheck(func(_ context.Context, ep config.Endpoint, _ time.Duration) (time.Duration, error) {
		switch ep.Address {
		case "1.1.1.1":
			return 100 * time.Millisecond, nil
		case "2.2.2.2":
			return 50 * time.Millisecond, nil
		case "3.3.3.3":
			return 200 * time.Millisecond, nil
		}
		return 0, errors.New("unreachable")
	})
	ep, err := sel.Select(context.Background(), config.DefaultConfig("dev"))
	if err != nil {
		t.Fatalf("select failed: %v", err)
	}
	if ep.Address != "2.2.2.2" {
		t.Fatalf("expected lowest-latency endpoint 2.2.2.2, got %s", ep.Address)
	}
}

func TestSelectorNoEndpoints(t *testing.T) {
	cat := discovery.NewCatalogue([]config.Endpoint{
		{Address: "1.1.1.1", Port: 2480, Proto: "udp", WARPSupported: false},
	}, time.Minute)
	sel := discovery.NewSelector(cat)
	_, err := sel.Select(context.Background(), config.DefaultConfig("dev"))
	if !errors.Is(err, discovery.ErrNoEndpoints) {
		t.Fatalf("expected ErrNoEndpoints, got %v", err)
	}
}

func TestSortByLatency(t *testing.T) {
	eps := []config.Endpoint{
		{Address: "a", Latency: 30 * time.Millisecond},
		{Address: "b", Latency: 10 * time.Millisecond},
		{Address: "c", Latency: 20 * time.Millisecond},
	}
	discovery.SortByLatency(eps)
	if eps[0].Address != "b" || eps[1].Address != "c" || eps[2].Address != "a" {
		t.Fatalf("sort failed: %+v", eps)
	}
}
