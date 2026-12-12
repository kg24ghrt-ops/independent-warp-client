// SPDX-License-Identifier: GPL-2.0-only

package cloudflare

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"independent-warp-client/config"
)

type regRequest struct {
	Model        string `json:"model"`
	Arch         string `json:"arch"`
	OS           string `json:"os"`
	OSVersion    string `json:"os_vers"`
	Device       string `json:"device"`
	InstallID    string `json:"install_id"`
	License      string `json:"license"`
	Referrer     string `json:"referrer"`
	Key          string `json:"key"`
	WarpEnabled  bool   `json:"warp_enabled"`
	Subscription string `json:"subscription"`
	AccountType  string `json:"account_type"`
}

type regResponse struct {
	Token    string                 `json:"token"`
	Expires  string                 `json:"expires"`
	Account  string                 `json:"account"`
	License  string                 `json:"license"`
	Response map[string]interface{} `json:"response,omitempty"`
	Config   map[string]interface{} `json:"config,omitempty"`
}

// Register performs a WARP registration against the configured endpoint.
func (c *Client) Register(ctx context.Context, cfg config.Config) (*Credentials, error) {
	req, err := newRegistrationRequest(ctx, cfg.ClientID, c.base)
	if err != nil {
		return nil, fmt.Errorf("build registration request: %w", err)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
			return nil, err
		}
		return nil, fmt.Errorf("registration request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read registration response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("registration failed: HTTP %d: %s", resp.StatusCode, sanitizeBody(body))
	}

	cred, err := parseRegistration(body)
	if err != nil {
		return nil, fmt.Errorf("parse registration response: %w", err)
	}
	cred.ClientID = cfg.ClientID
	cred.IssuedAt = time.Now()

	// Store credentials encrypted via the platform store.
	if err := c.store.Store(cred.ClientID, cred); err != nil {
		return nil, fmt.Errorf("store credentials: %w", err)
	}

	return cred, nil
}

func newRegistrationRequest(ctx context.Context, clientID, base string) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/reg", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json; charset=UTF-8")
	req.Header.Set("User-Agent", "WARP-Client/1.0")
	_ = clientID
	return req, nil
}

func parseRegistration(body []byte) (*Credentials, error) {
	var raw map[string]interface{}
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, err
	}
	cred := &Credentials{Raw: raw}
	if tok, ok := raw["token"].(string); ok {
		cred.Token = tok
	}
	if acct, ok := raw["account"].(string); ok {
		cred.Account = acct
	}
	if lic, ok := raw["license"].(string); ok {
		cred.License = lic
	}
	if exp, ok := raw["expires"].(string); ok {
		if t, err := time.Parse(time.RFC3339, exp); err == nil {
			cred.TokenExpires = t
		}
	}
	if cfg, ok := raw["config"].(map[string]interface{}); ok {
		if pk, _ := cfg["peer_public_key"].(string); pk != "" {
			cred.PeerPublicKey = pk
		}
		if ep, _ := cfg["assigned_endpoint"].(string); ep != "" {
			cred.AssignedEndpoint = ep
		}
	}
	return cred, nil
}

func sanitizeBody(body []byte) string {
	var v interface{}
	if err := json.Unmarshal(body, &v); err != nil {
		return "<unparseable>"
	}
	m, _ := v.(map[string]interface{})
	delete(m, "token")
	delete(m, "key")
	out, _ := json.Marshal(m)
	return string(out)
}
