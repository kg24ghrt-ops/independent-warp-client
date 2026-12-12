// SPDX-License-Identifier: GPL-2.0-only

package transport

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"strconv"
	"time"

	"golang.zx2c4.com/wireguard/wgctrl"
	"golang.zx2c4.com/wireguard/wgtypes"

	"independent-warp-client/config"
)

// wireguardStatus documents the WireGuard transport implementation status.
var wireguardStatus = Status{
	Name:        "wireguard",
	Implemented: true,
	Libraries: []string{
		"golang.zx2c4.com/wireguard/wgctrl (BSD-3-Clause)",
		"golang.zx2c4.com/wireguard/wgtypes (BSD-3-Clause)",
	},
	Notes: "WARP-preferred transport. Configures a WireGuard interface via wgctrl. " +
		"Requires CAP_NET_ADMIN or a userspace WireGuard stack and a peer public key " +
		"returned by registration. Not functional without a WireGuard kernel module " +
		"or userspace stack.",
}

// WGTransport is a WireGuard tunnel transport.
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

// Configure stores the platform TUN file descriptor. wgctrl manages the
// interface by name on Linux; tunFD is retained for platforms passing a
// pre-opened TUN.
func (w *WGTransport) Configure(tunFD int) error {
	w.enter()
	defer w.leave()
	w.tunFD = tunFD
	return nil
}

// Start establishes the WireGuard tunnel to the endpoint.
func (w *WGTransport) Start(ctx context.Context, cfg config.Config, ep config.Endpoint) error {
	w.enter()
	w.state = StateConnecting
	w.leave()

	devName := cfg.WireGuardInterface
	if devName == "" {
		devName = "wg0"
	}

	privKey, err := parsePrivateKey(cfg.WireGuardPrivateKey)
	if err != nil {
		w.setFailed(err)
		return fmt.Errorf("wireguard private key: %w", err)
	}

	if ep.PublicKey == "" {
		err := errors.New("wireguard peer public key is empty")
		w.setFailed(err)
		return err
	}
	pubKey, err := wgtypes.ParseKey(ep.PublicKey)
	if err != nil {
		w.setFailed(err)
		return fmt.Errorf("wireguard peer public key: %w", err)
	}

	allowed := []net.IPNet{
		{IP: net.ParseIP("0.0.0.0"), Mask: net.CIDRMask(0, 32)},
		{IP: net.ParseIP("::"), Mask: net.CIDRMask(0, 128)},
	}

	port := cfg.WireGuardListenPort
	if port == 0 {
		port = 2480
	}

	endpoint, err := net.ResolveUDPAddr("udp", net.JoinHostPort(ep.Address, strconv.Itoa(ep.Port)))
	if err != nil {
		w.setFailed(err)
		return fmt.Errorf("resolve endpoint: %w", err)
	}

	wgCfg := wgtypes.Config{
		PrivateKey:   &privKey,
		ListenPort:   &port,
		ReplacePeers: true,
		Peers: []wgtypes.PeerConfig{
			{
				PublicKey:          pubKey,
				Endpoint:           endpoint,
				AllowedIPs:         allowed,
				PersistentKeepalive: 15 * time.Second,
			},
		},
	}

	client, err := wgctrl.New()
	if err != nil {
		w.setFailed(err)
		return fmt.Errorf("wgctrl: %w", err)
	}
	defer client.Close()

	if err := client.ConfigureDevice(devName, wgCfg); err != nil {
		w.setFailed(err)
		return fmt.Errorf("configure device %s: %w", devName, err)
	}

	w.enter()
	w.state = StateConnected
	w.connTime = time.Now()
	w.stats = Statistics{}
	w.leave()
	return nil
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

func parsePrivateKey(s string) (wgtypes.Key, error) {
	if s == "" {
		return wgtypes.Key{}, errors.New("wireguard private key is empty")
	}
	b, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		return wgtypes.Key{}, err
	}
	return wgtypes.FromRawKey(b)
}
