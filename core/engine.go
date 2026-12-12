// SPDX-License-Identifier: GPL-2.0-only

// Package core provides the shared networking engine for the WARP client.
// It defines the tunnel interface, the connection engine, and wires together
// configuration, registration, discovery, diagnostics, and transports.
package core

import (
	"context"
	"time"

	"independent-warp-client/cloudflare"
	"independent-warp-client/config"
	"independent-warp-client/diagnostics"
)

// State is the current connection state.
type State string

const (
	// StateDisconnected is the initial / disconnected state.
	StateDisconnected State = "disconnected"
	// StateConnecting means a connection attempt is in progress.
	StateConnecting State = "connecting"
	// StateConnected means the tunnel is established.
	StateConnected State = "connected"
	// StateReconnecting means reconnection is in progress after a drop.
	StateReconnecting State = "reconnecting"
	// StateFailed means the last connection attempt failed.
	StateFailed State = "failed"
)

// Tunnel is the platform-facing tunnel handle. Implementations own a TUN
// interface (or equivalent) and route packets through the selected transport.
type Tunnel interface {
	// Start begins tunnel establishment using the given configuration and
	// selected endpoint. It blocks until the tunnel is up or an unrecoverable
	// error occurs.
	Start(ctx context.Context, cfg config.Config, ep config.Endpoint) error
	// Stop tears down the tunnel gracefully.
	Stop(ctx context.Context) error
	// State returns the current connection state.
	State() State
	// LastError returns the last connection error, if any.
	LastError() error
	// Statistics returns runtime tunnel statistics.
	Statistics() Statistics
}

// Statistics are runtime tunnel counters.
type Statistics struct {
	BytesIn       uint64        `json:"bytes_in"`
	BytesOut      uint64        `json:"bytes_out"`
	PacketsIn     uint64        `json:"packets_in"`
	PacketsOut    uint64        `json:"packets_out"`
	ConnectedFor  time.Duration `json:"connected_for"`
	Handshakes    uint64        `json:"handshakes"`
	LastHandshake time.Time     `json:"last_handshake,omitempty"`
}

// Engine orchestrates the connection lifecycle: register -> discover ->
// select endpoint -> establish tunnel.
type Engine struct {
	cfg      config.Config
	tunnel   Tunnel
	reg      cloudflare.Register
	disc     Discovery
	diag     diagnostics.Recorder
	state    State
	lastErr  error
	connTime time.Time
}

// Discovery abstracts endpoint discovery and health checking.
type Discovery interface {
	Select(ctx context.Context, cfg config.Config) (config.Endpoint, error)
}

// NewEngine creates a new connection engine.
func NewEngine(tunnel Tunnel, reg cloudflare.Register, disc Discovery, diag diagnostics.Recorder) *Engine {
	return &Engine{
		tunnel: tunnel,
		reg:    reg,
		disc:   disc,
		diag:   diag,
		state:  StateDisconnected,
	}
}

// Connect runs the full connection lifecycle.
func (e *Engine) Connect(ctx context.Context, cfg config.Config) error {
	e.cfg = cfg
	e.setState(StateConnecting)

	// Stage 1: Registration (separate from tunnel establishment).
	_, err := e.reg.Register(ctx, cfg)
	if err != nil {
		e.recordErr(diagnostics.StageRegistration, err, true)
		e.setState(StateFailed)
		return err
	}
	e.diag.Record(diagnostics.Event{
		Timestamp: time.Now(),
		Stage:     diagnostics.StageRegistration,
		Severity:  diagnostics.SeverityInfo,
		Message:   "registration complete",
	})

	// Stage 2: Endpoint discovery and selection.
	ep, err := e.disc.Select(ctx, cfg)
	if err != nil {
		e.recordErr(diagnostics.StageDiscovery, err, true)
		e.setState(StateFailed)
		return err
	}
	e.diag.Record(diagnostics.Event{
		Timestamp: time.Now(),
		Stage:     diagnostics.StageDiscovery,
		Severity:  diagnostics.SeverityInfo,
		Message:   "endpoint selected",
		Endpoint:  ep.Address,
		Latency:   ep.Latency,
	})

	// Stage 3: Establish the tunnel.
	if err := e.tunnel.Start(ctx, cfg, ep); err != nil {
		e.recordErr(diagnostics.StageTunnel, err, false)
		e.setState(StateFailed)
		return err
	}

	e.connTime = time.Now()
	e.setState(StateConnected)
	e.diag.Record(diagnostics.Event{
		Timestamp: time.Now(),
		Stage:     diagnostics.StageTunnel,
		Severity:  diagnostics.SeverityInfo,
		Message:   "tunnel established",
		Endpoint:  ep.Address,
	})
	return nil
}

// Disconnect tears down the tunnel.
func (e *Engine) Disconnect(ctx context.Context) error {
	if err := e.tunnel.Stop(ctx); err != nil {
		e.lastErr = err
		return err
	}
	e.setState(StateDisconnected)
	return nil
}

// State returns the current connection state.
func (e *Engine) State() State { return e.state }

// LastError returns the last connection error.
func (e *Engine) LastError() error { return e.lastErr }

func (e *Engine) setState(s State) { e.state = s }

func (e *Engine) recordErr(stage diagnostics.Stage, err error, retryable bool) {
	e.lastErr = err
	e.diag.RecordFailure(diagnostics.FailureRecord{
		Timestamp: time.Now(),
		Stage:     stage,
		Reason:    err.Error(),
		Retryable: retryable,
	})
	e.diag.Record(diagnostics.Event{
		Timestamp: time.Now(),
		Stage:     stage,
		Severity:  diagnostics.SeverityError,
		Message:   err.Error(),
	})
}

// Diagnostics returns the current diagnostics report.
func (e *Engine) Diagnostics() diagnostics.Report {
	r := e.diag.Snapshot()
	r.Connected = e.state == StateConnected
	return r
}
