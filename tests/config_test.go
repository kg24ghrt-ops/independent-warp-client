// SPDX-License-Identifier: GPL-2.0-only

package tests

import (
	"testing"

	"independent-warp-client/config"
)

func TestDefaultConfigValid(t *testing.T) {
	c := config.DefaultConfig("device-1")
	if err := c.Validate(); err != nil {
		t.Fatalf("default config should validate: %v", err)
	}
}

func TestConfigValidateEmptyClientID(t *testing.T) {
	c := config.DefaultConfig("")
	if err := c.Validate(); err == nil {
		t.Fatal("expected validation error for empty client_id")
	}
}

func TestConfigValidateUnknownTransport(t *testing.T) {
	c := config.DefaultConfig("device-1")
	c.Transport = "bogus"
	if err := c.Validate(); err == nil {
		t.Fatal("expected validation error for unknown transport")
	}
}

func TestConfigEndpointPortRange(t *testing.T) {
	c := config.DefaultConfig("device-1")
	c.Endpoints = []config.Endpoint{{Address: "1.1.1.1", Port: 0}}
	if err := c.Validate(); err == nil {
		t.Fatal("expected validation error for port 0")
	}
	c.Endpoints = []config.Endpoint{{Address: "1.1.1.1", Port: 70000}}
	if err := c.Validate(); err == nil {
		t.Fatal("expected validation error for port > 65535")
	}
}
