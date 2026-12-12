// SPDX-License-Identifier: GPL-2.0-only

// Package diagnostics provides connection diagnostics reporting for the WARP
// client. It records registration, discovery, handshake, and tunnel events
// and produces a human/machine-readable diagnostics report.
package diagnostics

import (
	"time"
)

// Severity classifies the seriousness of a diagnostic event.
type Severity string

const (
	// SeverityInfo is an informational event.
	SeverityInfo Severity = "info"
	// SeverityWarn is a non-fatal warning.
	SeverityWarn Severity = "warn"
	// SeverityError is a fatal error that blocked a stage.
	SeverityError Severity = "error"
)

// Stage identifies a stage of the connection lifecycle.
type Stage string

const (
	// StageConfig is configuration loading/validation.
	StageConfig Stage = "config"
	// StageRegistration is Cloudflare WARP registration.
	StageRegistration Stage = "registration"
	// StageDiscovery is endpoint discovery and health checking.
	StageDiscovery Stage = "discovery"
	// StageHandshake is tunnel cryptographic handshake.
	StageHandshake Stage = "handshake"
	// StageTunnel is established tunnel traffic.
	StageTunnel Stage = "tunnel"
)

// Event is a single recorded diagnostic event.
type Event struct {
	Timestamp time.Time     `json:"timestamp"`
	Stage     Stage         `json:"stage"`
	Severity  Severity      `json:"severity"`
	Message   string        `json:"message"`
	Endpoint  string        `json:"endpoint,omitempty"`
	Err       string        `json:"error,omitempty"`
	Latency   time.Duration `json:"latency_ms,omitempty"`
}

// FailureRecord records the reason a connection attempt failed.
type FailureRecord struct {
	Timestamp time.Time `json:"timestamp"`
	Stage     Stage     `json:"stage"`
	Reason    string    `json:"reason"`
	Endpoint  string    `json:"endpoint,omitempty"`
	Retryable bool      `json:"retryable"`
}

// Report is the connection diagnostics report.
type Report struct {
	ClientID         string          `json:"client_id"`
	SelectedEndpoint string          `json:"selected_endpoint,omitempty"`
	Transport        string          `json:"transport,omitempty"`
	Events           []Event         `json:"events"`
	Failures         []FailureRecord `json:"failures"`
	Connected        bool            `json:"connected"`
	LastError        string          `json:"last_error,omitempty"`
}

// Recorder records diagnostic events and failures.
type Recorder interface {
	Record(e Event)
	RecordFailure(f FailureRecord)
	Snapshot() Report
	Clear()
}

// NewReport creates an empty report.
func NewReport(clientID string) Report {
	return Report{
		ClientID:  clientID,
		Connected: false,
		Events:    []Event{},
		Failures:  []FailureRecord{},
	}
}

// InMemoryRecorder is a thread-safe in-memory diagnostics recorder.
type InMemoryRecorder struct {
	mu  chan struct{}
	rep Report
}

// NewInMemoryRecorder returns a recorder backed by an in-memory report.
func NewInMemoryRecorder(clientID string) *InMemoryRecorder {
	return &InMemoryRecorder{
		mu:  make(chan struct{}, 1),
		rep: NewReport(clientID),
	}
}

func (r *InMemoryRecorder) enter() { r.mu <- struct{}{} }
func (r *InMemoryRecorder) leave() { <-r.mu }

// Record appends an event to the report.
func (r *InMemoryRecorder) Record(e Event) {
	r.enter()
	r.rep.Events = append(r.rep.Events, e)
	r.leave()
}

// RecordFailure appends a failure record to the report.
func (r *InMemoryRecorder) RecordFailure(f FailureRecord) {
	r.enter()
	r.rep.Failures = append(r.rep.Failures, f)
	if f.Severity() == SeverityError {
		r.rep.LastError = f.Reason
	}
	r.leave()
}

// Snapshot returns a copy of the current report.
func (r *InMemoryRecorder) Snapshot() Report {
	r.enter()
	defer r.leave()
	out := r.rep
	out.Events = append([]Event{}, r.rep.Events...)
	out.Failures = append([]FailureRecord{}, r.rep.Failures...)
	return out
}

// Clear resets the report.
func (r *InMemoryRecorder) Clear() {
	r.enter()
	r.rep = NewReport(r.rep.ClientID)
	r.leave()
}

// Severity returns the severity of the failure record based on retryability.
func (f FailureRecord) Severity() Severity {
	if f.Retryable {
		return SeverityWarn
	}
	return SeverityError
}
