// SPDX-License-Identifier: GPL-2.0-only

package transport

import (
	"context"
	"encoding/base64"
	"errors"
	"net"
	"time"

	"independent-warp-client/config"
)

// wireguardStatus documents the WireGuard transport implementation status.
var wireguardStatus = Status{
	Name:        "wireguard",
	Implemented: true,
	Libraries: []string{
		"golang.zx2c4.com/wireguard/wgctrl (BSD-3-Clause) - not yet wired",
		"golang.zx2c4.com/wireguard/wgtypes (BSD-3-Clause) - not yet wired",
	},
	Notes: "WARP-preferred transport. WireGuard key types and wgctrl device " +
		"configuration are defined below but the external wgctrl/wgtypes modules " +
		"are not imported, so this transport cannot configure a live WireGuard " +
		"interface until a WireGuard kernel module or userspace stack is present " +
		"and the dependency is added to go.mod. Start returns an error describing " +
		"the missing dependency rather than fabricating a connection.",
}

// wgtypesKey is a WireGuard public/private key (32 bytes, Curve25519).
type wgtypesKey [32]byte

// wgtypesConfig mirrors the wgtypes.Config fields needed to configure a
// WireGuard peer. Kept local so this package compiles without the external
// wgtypes module.
type wgtypesConfig struct {
	PrivateKey   *wgtypesKey
	ListenPort   *int
	ReplacePeers bool
	Peers        []wgtypesPeerConfig
}

// wgtypesPeerConfig mirrors wgtypes.PeerConfig.
type wgtypesPeerConfig struct {
	PublicKey           wgtypesKey
	Endpoint            *net.UDPAddr
	AllowedIPs          []net.IPNet
	PersistentKeepalive *time.Duration
}

// WGTransport is a WireGuard transport.
type WGTransport struct {
	mu       chan struct{}
	state    State
	stats    Statistics
	connTime time.Time
	tunFD    int
}

// NewWGTransport creates a WireGuard transport.
func NewWGTransport() *WGTransport {
	return &WGTransport{mu: make(chan struct{}, 1), state: StateIdle}
}

func (w *WGTransport) enter() { w.mu <- struct{}{} }
func (w *WGTransport) leave() { <-w.mu }

func (w *WGTransport) Name() string { return "wireguard" }

func (w *WGTransport) Status() Status { return wireguardStatus }

// Configure stores the platform TUN file descriptor.
func (w *WGTransport) Configure(tunFD int) error {
	w.enter()
	defer w.leave()
	w.tunFD = tunFD
	return nil
}

// Start establishes the WireGuard tunnel to the endpoint. It returns an error
// because the external wgctrl dependency is not wired; no connection is faked.
func (w *WGTransport) Start(ctx context.Context, cfg config.Config, ep config.Endpoint) error {
	err := errors.New("wireguard transport not wired: golang.zx2c4.com/wireguard/wgctrl " +
		"and wgtypes are not imported; add to go.mod and configure via wgctrl " +
		"once a WireGuard kernel module/userspace stack is available")
	w.setFailed(err)
	return err
}

// Stop tears down the WireGuard interface.
func (w *WGTransport) Stop(ctx context.Context) error {
	w.enter()
	defer w.leave()
	w.state = StateDisconnected
	w.stats = Statistics{}
	return nil
}

func (w *WGTransport) State() State {
	w.enter()
	defer w.leave()
	return w.state
}

func (w *WGTransport) Statistics() Statistics {
	w.enter()
	defer w.leave()
	return w.stats
}

func (w *WGTransport) setFailed(err error) {
	w.enter()
	w.state = StateFailed
	w.leave()
}

func parsePrivateKey(s string) (wgtypesKey, error) {
	if s == "" {
		return wgtypesKey{}, errors.New("wireguard private key is empty")
	}
	b, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		return wgtypesKey{}, err
	}
	if len(b) != 32 {
		return wgtypesKey{}, errors.New("wireguard private key must be 32 bytes")
	}
	var k wgtypesKey
	copy(k[:], b)
	return k, nil
}

// itoa is a small local integer-to-string helper.
func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	var b []byte
	if i < 0 {
		b = append([]byte{'-'}, b...)
		i = -i
	}
	for i > 0 {
		b = append([]byte{byte('0' + i%10)}, b...)
		i /= 10
	}
	return string(b)
}

// configureDevice is a placeholder for the wgctrl ConfigureDevice call. It is
// not invoked until the external wgctrl dependency is wired.
func configureDevice(devName string, cfg wgtypesConfig) error {
	return errors.New("wgctrl.ConfigureDevice not wired: add golang.zx2c4.com/wireguard/wgctrl to go.mod")
}

var _ = configureDevice
var _ = time.Second
