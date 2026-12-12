// SPDX-License-Identifier: GPL-2.0-only

package tests

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"independent-warp-client/cloudflare"
	"independent-warp-client/config"
	"independent-warp-client/security"
)

type mockStore struct {
	data map[string]interface{}
}

func (m *mockStore) Store(key string, value interface{}) error {
	if m.data == nil {
		m.data = map[string]interface{}{}
	}
	m.data[key] = value
	return nil
}
func (m *mockStore) Load(key string, value interface{}) error { return nil }
func (m *mockStore) Delete(key string) error                  { return nil }

func TestCloudflareRegisterRoundTrip(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/reg" {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"token":    "abcd1234",
			"account":  "acct-1",
			"license":  "free",
			"expires":  "2027-01-01T00:00:00Z",
			"config": map[string]interface{}{
				"peer_public_key":    "bmXOC+F1FxEMF9dyiK2H5/1SUtzH0JuVo51h2wPfgyo=",
				"assigned_endpoint":  "162.159.192.3",
			},
		})
	}))
	defer srv.Close()

	store := &mockStore{}
	c := cloudflare.NewClient(store, srv.URL)
	cred, err := c.Register(context.Background(), config.DefaultConfig("dev-1"))
	if err != nil {
		t.Fatalf("register failed: %v", err)
	}
	if cred.Token != "abcd1234" {
		t.Fatalf("unexpected token: %s", cred.Token)
	}
	if cred.PeerPublicKey == "" {
		t.Fatal("expected peer public key")
	}
	if cred.AssignedEndpoint != "162.159.192.3" {
		t.Fatalf("unexpected endpoint: %s", cred.AssignedEndpoint)
	}
	if _, ok := store.data["dev-1"]; !ok {
		t.Fatal("expected credentials to be stored")
	}
	sanitized := cred.Sanitize()
	if _, ok := sanitized["token"]; ok {
		t.Fatal("token must not appear in sanitized output")
	}
}

func TestCloudflareRegisterError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
	}))
	defer srv.Close()
	c := cloudflare.NewClient(&mockStore{}, srv.URL)
	_, err := c.Register(context.Background(), config.DefaultConfig("dev-1"))
	if err == nil {
		t.Fatal("expected registration error")
	}
}
