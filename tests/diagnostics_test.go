// SPDX-License-Identifier: GPL-2.0-only

package tests

import (
	"testing"
	"time"

	"independent-warp-client/diagnostics"
)

func TestDiagnosticsRecordAndSnapshot(t *testing.T) {
	r := diagnostics.NewInMemoryRecorder("device-1")
	r.Record(diagnostics.Event{
		Timestamp: time.Now(),
		Stage:     diagnostics.StageRegistration,
		Severity:  diagnostics.SeverityInfo,
		Message:   "registered",
	})
	r.RecordFailure(diagnostics.FailureRecord{
		Timestamp: time.Now(),
		Stage:     diagnostics.StageDiscovery,
		Reason:    "no endpoint",
		Retryable: true,
	})
	rep := r.Snapshot()
	if rep.ClientID != "device-1" {
		t.Fatalf("unexpected client id: %s", rep.ClientID)
	}
	if len(rep.Events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(rep.Events))
	}
	if len(rep.Failures) != 1 {
		t.Fatalf("expected 1 failure, got %d", len(rep.Failures))
	}
	if rep.Events[0].Message != "registered" {
		t.Fatalf("unexpected event message: %s", rep.Events[0].Message)
	}
	if rep.Failures[0].Reason != "no endpoint" {
		t.Fatalf("unexpected failure reason: %s", rep.Failures[0].Reason)
	}
	if !rep.Failures[0].Retryable {
		t.Fatal("expected retryable failure")
	}
}

func TestDiagnosticsClear(t *testing.T) {
	r := diagnostics.NewInMemoryRecorder("device-1")
	r.Record(diagnostics.Event{Message: "x"})
	r.Clear()
	rep := r.Snapshot()
	if len(rep.Events) != 0 {
		t.Fatal("expected events to be cleared")
	}
	if rep.ClientID != "device-1" {
		t.Fatal("client id should survive clear")
	}
}

func TestDiagnosticsConnectedFlag(t *testing.T) {
	r := diagnostics.NewInMemoryRecorder("device-1")
	rep := r.Snapshot()
	if rep.Connected {
		t.Fatal("expected not connected")
	}
}
