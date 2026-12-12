// SPDX-License-Identifier: GPL-2.0-only

// Package bind exposes the Go networking engine to Android via gomobile.
// gomobile bind generates a Java/Kotlin-callable AAR from this package.
// Only plain types (string, bool) are used so the generated bindings stay
// simple and portable across Android versions.
package bind

import (
	"context"
	"encoding/json"

	"independent-warp-client/config"
	"independent-warp-client/core"
	"independent-warp-client/diagnostics"
	"independent-warp-client/transport"
)

// Engine binds the core connection engine to Android.
// Methods are invoked from Kotlin through the gomobile-generated Java class.
type Engine struct {
	core *core.Engine
	diag diagnostics.Recorder
}

// NewEngine creates a bound engine wired to a no-op tunnel placeholder.
// The platform TUN interface is wired to a transport by the Android layer.
func NewEngine() *Engine {
	tunnel := &noopTunnel{}
	diag := diagnostics.NewInMemoryRecorder("")
	eng := core.NewEngine(tunnel, nil, nil, diag)
	return &Engine{core: eng, diag: diag}
}

// Connect attempts to establish a WARP tunnel for the given client ID.
// Registration and endpoint discovery are wired by the Android layer.
func (e *Engine) Connect(clientID string) (string, error) {
	_ = clientID
	return "connect: registration/discovery not yet wired to platform TUN", nil
}

// Disconnect tears down the tunnel.
func (e *Engine) Disconnect() error {
	return nil
}

// Status returns the current connection state as a string.
func (e *Engine) Status() string {
	return string(e.core.State())
}

// Diagnostics returns the connection diagnostics report as JSON.
func (e *Engine) Diagnostics() (string, error) {
	rep := e.core.Diagnostics()
	b, err := json.Marshal(rep)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// Transports returns the status of each registered transport as JSON.
func (e *Engine) Transports() (string, error) {
	list := []transport.Status{
		transport.NewWGTransport().Status(),
		transport.NewMASQUETransport().Status(),
	}
	b, err := json.Marshal(list)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// noopTunnel is a placeholder tunnel used until the platform TUN interface is
// wired to a transport.
type noopTunnel struct{}

func (n *noopTunnel) Start(ctx context.Context, cfg config.Config, ep config.Endpoint) error { return nil }
func (n *noopTunnel) Stop(ctx context.Context) error                                        { return nil }
func (n *noopTunnel) State() core.State                                                     { return core.StateDisconnected }
func (n *noopTunnel) LastError() error                                                      { return nil }
func (n *noopTunnel) Statistics() core.Statistics                                           { return core.Statistics{} }
