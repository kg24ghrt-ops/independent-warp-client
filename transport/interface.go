// SPDX-License-Identifier: GPL-2.0-only

// Package transport defines the modular tunnel transport interface and
// protocol implementations. Each transport owns connection lifecycle,
// handshake, and packet IO through a platform-provided TUN interface.
package transport

import (
	"context"
	"time"

	"independent-warp-client/config"
)

// State is a transport connection state.
type State string

const (
	StateIdle         State = "idle"
	StateConnecting   State = "connecting"
	StateConnected    State = "connected"
	StateDisconnected State = "disconnected"
	StateFailed       State = "failed"
)

// Transport is a tunnel transport implementation. Implementations must be
// safe for concurrent use and must respect context cancellation.
type Transport interface {
	// Name returns the protocol name (e.g. "wireguard", "masque").
	Name() string
	// Status returns implementation status documentation.
	Status() Status
	// Configure wires the transport to a platform TUN file descriptor.
	Configure(tunFD int) error
	// Start establishes the tunnel to the given endpoint. Blocks until up or
	// an unrecoverable error / context cancellation.
	Start(ctx context.Context, cfg config.Config, ep config.Endpoint) error
	// Stop tears down the tunnel gracefully.
	Stop(ctx context.Context) error
	// State returns the current transport state.
	State() State
	// Statistics returns runtime counters.
	Statistics() Statistics
}

// Statistics are transport-level counters.
type Statistics struct {
	BytesIn       uint64        `json:"bytes_in"`
	BytesOut      uint64        `json:"bytes_out"`
	PacketsIn     uint64        `json:"packets_in"`
	PacketsOut    uint64        `json:"packets_out"`
	ConnectedFor  time.Duration `json:"connected_for"`
	LastHandshake time.Time     `json:"last_handshake,omitempty"`
}

// Status documents the implementation status of a protocol.
type Status struct {
	// Name is the protocol name.
	Name string `json:"name"`
	// Implemented indicates the protocol is functional and tested.
	Implemented bool `json:"implemented"`
	// Libraries lists required third-party libraries and their licenses.
	Libraries []string `json:"libraries"`
	// Notes documents lifecycle, limitations, and error handling.
	Notes string `json:"notes"`
}
