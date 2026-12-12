// SPDX-License-Identifier: GPL-2.0-only

package cloudflare

import (
	"context"
	"net/http"
	"time"

	"independent-warp-client/config"
	"independent-warp-client/security"
)

// Register performs Cloudflare WARP registration and returns credentials.
type Register interface {
	// Register registers the client with Cloudflare and stores the resulting
	// credentials via the provided Store. It is separate from tunnel setup.
	Register(ctx context.Context, cfg config.Config) (*Credentials, error)
}

// Credentials are the WARP registration credentials. They must be stored
// encrypted and never logged.
type Credentials struct {
	Token            string                 `json:"-"`
	TokenExpires     time.Time              `json:"token_expires,omitempty"`
	Account          string                 `json:"account,omitempty"`
	License          string                 `json:"-"`
	PeerPublicKey    string                 `json:"peer_public_key,omitempty"`
	AssignedEndpoint string                 `json:"assigned_endpoint,omitempty"`
	ClientID         string                 `json:"client_id,omitempty"`
	IssuedAt         time.Time              `json:"issued_at,omitempty"`
	Raw              map[string]interface{} `json:"-"`
}

// Sanitize returns a copy of credentials safe for inclusion in diagnostics.
func (c *Credentials) Sanitize() map[string]interface{} {
	return map[string]interface{}{
		"account":           c.Account,
		"client_id":         c.ClientID,
		"peer_public_key":   c.PeerPublicKey,
		"assigned_endpoint": c.AssignedEndpoint,
		"issued_at":         c.IssuedAt,
		"token_expires":     c.TokenExpires,
	}
}

// Client is an HTTP-based Cloudflare WARP registration client.
type Client struct {
	http  *http.Client
	store security.Store
	base  string
}

// NewClient creates a registration client. base is the registration endpoint.
func NewClient(store security.Store, base string) *Client {
	if base == "" {
		base = "https://api.cloudflareclient.com/v2a1234"
	}
	return &Client{
		http:  &http.Client{Timeout: 30 * time.Second},
		store: store,
		base:  base,
	}
}

var _ Register = (*Client)(nil)
