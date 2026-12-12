// SPDX-License-Identifier: GPL-2.0-only

// Package config manages client configuration. Configuration is intentionally
// small and serializable to JSON for platform storage.
package config

import (
	"errors"
	"time"
)

// TransportType selects the tunnel transport.
type TransportType string

const (
	// TransportWireGuard is the WireGuard tunnel transport (WARP-preferred).
	TransportWireGuard TransportType = "wireguard"
	// TransportMASQUE is the MASQUE / HTTP/3 CONNECT-UDP transport.
	TransportMASQUE TransportType = "masque"
	// TransportNone disables tunneling.
	TransportNone TransportType = "none"
)

// Config is the client configuration.
type Config struct {
	// ClientID is the device/client identifier (UUID).
	ClientID string `json:"client_id"`
	// Transport selects the tunnel transport.
	Transport TransportType `json:"transport"`
	// Endpoints is the user-configured endpoint catalogue (override).
	Endpoints []Endpoint `json:"endpoints,omitempty"`
	// AutoSelect enables automatic endpoint selection by measured quality.
	AutoSelect bool `json:"auto_select"`
	// DiscoveryCacheTTL is how long a discovered endpoint is cached.
	DiscoveryCacheTTL time.Duration `json:"discovery_cache_ttl"`
	// ConnectTimeout is the maximum time to wait for tunnel establishment.
	ConnectTimeout time.Duration `json:"connect_timeout"`
	// MaxConnectRetries is the maximum number of connection retries.
	MaxConnectRetries int `json:"max_connect_retries"`
	// RetryBackoff is the base backoff between retries.
	RetryBackoff time.Duration `json:"retry_backoff"`
	// DNS servers to push into the tunnel interface.
	DNS []string `json:"dns,omitempty"`
	// ExcludeRanges are IP ranges not to route through the tunnel.
	ExcludeRanges []string `json:"exclude_ranges,omitempty"`
	// RegistrationEndpoint is the Cloudflare registration URL override.
	RegistrationEndpoint string `json:"registration_endpoint,omitempty"`
	// WireGuardInterface is the WireGuard interface name to configure.
	WireGuardInterface string `json:"wireguard_interface,omitempty"`
	// WireGuardPrivateKey is the local base64-encoded WireGuard private key.
	WireGuardPrivateKey string `json:"-"`
	// WireGuardListenPort is the local WireGuard listen port.
	WireGuardListenPort int `json:"wireguard_listen_port,omitempty"`
}

// Endpoint is a Cloudflare edge endpoint candidate.
type Endpoint struct {
	// Address is the IP address or hostname.
	Address string `json:"address"`
	// Port is the endpoint port.
	Port int `json:"port"`
	// Proto is the transport protocol ("udp" or "tcp").
	Proto string `json:"proto"`
	// IPv6 indicates an IPv6 endpoint.
	IPv6 bool `json:"ipv6"`
	// WARPSupported indicates the endpoint is known to support WARP.
	WARPSupported bool `json:"warp_supported"`
	// PublicKey is the WireGuard peer public key for this endpoint.
	PublicKey string `json:"public_key,omitempty"`
	// Latency is the last measured round-trip latency.
	Latency time.Duration `json:"latency,omitempty"`
	// LastSuccess is the last time the endpoint was successfully used.
	LastSuccess time.Time `json:"last_success,omitempty"`
	// Enabled enables/disables this endpoint.
	Enabled bool `json:"enabled"`
}

// DefaultConfig returns a sensible default configuration.
func DefaultConfig(clientID string) Config {
	return Config{
		ClientID:             clientID,
		Transport:            TransportWireGuard,
		AutoSelect:           true,
		DiscoveryCacheTTL:    15 * time.Minute,
		ConnectTimeout:       30 * time.Second,
		MaxConnectRetries:    3,
		RetryBackoff:         2 * time.Second,
		DNS:                  []string{"1.1.1.1", "1.0.0.1"},
		ExcludeRanges:        []string{},
		RegistrationEndpoint: "https://api.cloudflareclient.com/v2a1234",
	}
}

// Validate checks the configuration for consistency.
func (c Config) Validate() error {
	if c.ClientID == "" {
		return errors.New("client_id is required")
	}
	switch c.Transport {
	case TransportWireGuard, TransportMASQUE, TransportNone:
	default:
		return errors.New("unknown transport: " + string(c.Transport))
	}
	if c.ConnectTimeout <= 0 {
		return errors.New("connect_timeout must be positive")
	}
	if c.MaxConnectRetries < 0 {
		return errors.New("max_connect_retries must not be negative")
	}
	for _, e := range c.Endpoints {
		if e.Address == "" {
			return errors.New("endpoint address is required")
		}
		if e.Port <= 0 || e.Port > 65535 {
			return errors.New("endpoint port out of range")
		}
	}
	return nil
}
