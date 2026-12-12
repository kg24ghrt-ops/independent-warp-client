// SPDX-License-Identifier: GPL-2.0-only

package transport

import (
	"context"
	"errors"

	"independent-warp-client/config"
)

// masqueStatus documents the MASQUE / HTTP/3 CONNECT-UDP transport status.
var masqueStatus = Status{
	Name:        "masque",
	Implemented: false,
	Libraries: []string{
		"No third-party library selected yet (see NOTES).",
	},
	Notes: "MASQUE / HTTP/3 CONNECT-UDP is a Cloudflare-supported tunnel mechanism " +
		"but requires an HTTP/3 CONNECT-UDP client implementation. No maintained, " +
		"minimal Go library was adopted to avoid unnecessary dependencies. This " +
		"transport is intentionally not implemented; Start returns an error. " +
		"Evaluate github.com/marten-seemann/qtls or similar only after license " +
		"and dependency review.",
}

// MASQUETransport is a placeholder MASQUE transport.
type MASQUETransport struct{}

func NewMASQUETransport() *MASQUETransport { return &MASQUETransport{} }

func (m *MASQUETransport) Name() string { return "masque" }

func (m *MASQUETransport) Status() Status { return masqueStatus }

func (m *MASQUETransport) Configure(tunFD int) error { return nil }

func (m *MASQUETransport) Start(ctx context.Context, cfg config.Config, ep config.Endpoint) error {
	return errors.New("masque transport not implemented: no HTTP/3 CONNECT-UDP client adopted")
}

func (m *MASQUETransport) Stop(ctx context.Context) error { return nil }

func (m *MASQUETransport) State() State { return StateIdle }

func (m *MASQUETransport) Statistics() Statistics { return Statistics{} }

var _ Transport = (*MASQUETransport)(nil)
