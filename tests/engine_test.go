// SPDX-License-Identifier: GPL-2.0-only

package tests

import (
	"context"
	"errors"
	"testing"

	"independent-warp-client/cloudflare"
	"independent-warp-client/core"
	"independent-warp-client/config"
	"independent-warp-client/diagnostics"
	"independent-warp-client/discovery"
)

type mockTunnel struct {
	state  core.State
	err    error
	startC int
	stopC  int
}

func (m *mockTunnel) Start(ctx context.Context, cfg config.Config, ep config.Endpoint) error {
	m.startC++
	if m.err != nil {
		return m.err
	}
	m.state = core.StateConnected
	return nil
}
func (m *mockTunnel) Stop(ctx context.Context) error { m.stopC++; m.state = core.StateDisconnected; return nil }
func (m *mockTunnel) State() core.State              { return m.state }
func (m *mockTunnel) LastError() error               { return m.err }
func (m *mockTunnel) Statistics() core.Statistics    { return core.Statistics{} }

type mockRegister struct {
	err error
}

func (m *mockRegister) Register(ctx context.Context, cfg config.Config) (*cloudflare.Credentials, error) {
	if m.err != nil {
		return nil, m.err
	}
	return &cloudflare.Credentials{Token: "tok"}, nil
}

type mockDiscovery struct {
	ep  config.Endpoint
	err error
}

func (m *mockDiscovery) Select(ctx context.Context, cfg config.Config) (config.Endpoint, error) {
	return m.ep, m.err
}

func TestEngineConnectSuccess(t *testing.T) {
	tun := &mockTunnel{}
	eng := core.NewEngine(tun, &mockRegister{}, &mockDiscovery{ep: config.Endpoint{Address: "1.1.1.1", PublicKey: "abc"}}, diagnostics.NewInMemoryRecorder("dev"))
	if err := eng.Connect(context.Background(), config.DefaultConfig("dev")); err != nil {
		t.Fatalf("connect failed: %v", err)
	}
	if eng.State() != core.StateConnected {
		t.Fatalf("expected connected, got %s", eng.State())
	}
	if tun.startC != 1 {
		t.Fatalf("expected tunnel start called once, got %d", tun.startC)
	}
}

func TestEngineConnectRegistrationFailure(t *testing.T) {
	tun := &mockTunnel{}
	eng := core.NewEngine(tun, &mockRegister{err: errors.New("reg fail")}, &mockDiscovery{}, diagnostics.NewInMemoryRecorder("dev"))
	if err := eng.Connect(context.Background(), config.DefaultConfig("dev")); err == nil {
		t.Fatal("expected connect to fail on registration error")
	}
	if eng.State() != core.StateFailed {
		t.Fatalf("expected failed state, got %s", eng.State())
	}
}

func TestEngineConnectDiscoveryFailure(t *testing.T) {
	tun := &mockTunnel{}
	eng := core.NewEngine(tun, &mockRegister{}, &mockDiscovery{err: errors.New("no ep")}, diagnostics.NewInMemoryRecorder("dev"))
	if err := eng.Connect(context.Background(), config.DefaultConfig("dev")); err == nil {
		t.Fatal("expected connect to fail on discovery error")
	}
	if tun.startC != 0 {
		t.Fatalf("tunnel should not start on discovery failure, got %d", tun.startC)
	}
}

func TestEngineDiagnostics(t *testing.T) {
	tun := &mockTunnel{}
	eng := core.NewEngine(tun, &mockRegister{}, &mockDiscovery{ep: config.Endpoint{Address: "1.1.1.1", PublicKey: "abc"}}, diagnostics.NewInMemoryRecorder("dev"))
	_ = eng.Connect(context.Background(), config.DefaultConfig("dev"))
	rep := eng.Diagnostics()
	if !rep.Connected {
		t.Fatal("expected connected report")
	}
	if rep.ClientID != "dev" {
		t.Fatalf("unexpected client id: %s", rep.ClientID)
	}
}
