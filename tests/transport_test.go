// SPDX-License-Identifier: GPL-2.0-only

package tests

import (
	"testing"

	"independent-warp-client/transport"
)

func TestWireGuardStatus(t *testing.T) {
	w := transport.NewWGTransport()
	s := w.Status()
	if s.Name != "wireguard" {
		t.Fatalf("unexpected transport name: %s", s.Name)
	}
	if !s.Implemented {
		t.Fatal("wireguard transport should be implemented")
	}
	if len(s.Libraries) == 0 {
		t.Fatal("expected library documentation")
	}
}

func TestMASQUEStatus(t *testing.T) {
	m := transport.NewMASQUETransport()
	s := m.Status()
	if s.Name != "masque" {
		t.Fatalf("unexpected transport name: %s", s.Name)
	}
	if s.Implemented {
		t.Fatal("masque transport should not be marked implemented")
	}
}

func TestTransportsImplementInterface(t *testing.T) {
	var _ transport.Transport = transport.NewWGTransport()
	var _ transport.Transport = transport.NewMASQUETransport()
}
