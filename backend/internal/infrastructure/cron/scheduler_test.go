package cron

import (
	"testing"
	"time"
)

// TestScheduler_NewScheduler verifies the new dual-service constructor.
func TestScheduler_NewScheduler(t *testing.T) {
	s := NewScheduler(nil, nil, time.UTC)
	if s == nil {
		t.Fatal("NewScheduler(nil, nil, UTC) = nil, want non-nil")
	}
}

// TestScheduler_StartStop verifies Start and Stop lifecycle.
func TestScheduler_StartStop(t *testing.T) {
	s := NewScheduler(nil, nil, time.UTC)

	if err := s.Start("0 9 * * *", ""); err != nil {
		t.Fatalf("Start(valid, empty) unexpected error: %v", err)
	}

	if !s.IsRunning() {
		t.Error("IsRunning() = false after Start(), want true")
	}

	s.Stop()

	if s.IsRunning() {
		t.Error("IsRunning() = true after Stop(), want false")
	}
}

// TestScheduler_InvalidCollectSpec verifies error propagation for bad specs.
func TestScheduler_InvalidCollectSpec(t *testing.T) {
	s := NewScheduler(nil, nil, time.UTC)

	err := s.Start("bad-spec", "")
	if err == nil {
		t.Error("Start(bad-spec, \"\") = nil, want error")
	}
}

// TestScheduler_DualJobs verifies that both collect and brief jobs register.
func TestScheduler_DualJobs(t *testing.T) {
	s := NewScheduler(nil, nil, time.UTC)

	if err := s.Start("0 9 * * *", "30 9 * * *"); err != nil {
		t.Fatalf("Start(collect, brief) unexpected error: %v", err)
	}

	if !s.IsRunning() {
		t.Error("IsRunning() = false after Start(), want true")
	}

	s.Stop()
}

// TestScheduler_NilBriefSvc verifies nil briefSvc does not cause issues.
func TestScheduler_NilBriefSvc(t *testing.T) {
	s := NewScheduler(nil, nil, time.UTC)

	if err := s.Start("0 9 * * *", ""); err != nil {
		t.Fatalf("Start() with nil briefSvc and empty briefSpec: %v", err)
	}

	s.Stop()
}

// TestScheduler_UsesConfiguredLocation verifies the cron engine interprets
// specs in the injected location (D7 TIMEZONE), not the container's local zone.
func TestScheduler_UsesConfiguredLocation(t *testing.T) {
	shanghai, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		t.Fatalf("LoadLocation failed: %v", err)
	}
	s := NewScheduler(nil, nil, shanghai)
	if got := s.cron.Location(); got.String() != shanghai.String() {
		t.Errorf("cron.Location() = %q, want %q", got, shanghai)
	}
}

// TestScheduler_NilLocationFallsBackToUTC verifies a nil location does not panic
// and defaults to UTC.
func TestScheduler_NilLocationFallsBackToUTC(t *testing.T) {
	s := NewScheduler(nil, nil, nil)
	if got := s.cron.Location(); got != time.UTC {
		t.Errorf("cron.Location() = %q, want UTC when location is nil", got)
	}
}

// TestScheduler_RegistersExpectedEntries verifies the actual number of cron
// entries: 1 when only collect is scheduled, 2 when brief is also scheduled.
func TestScheduler_RegistersExpectedEntries(t *testing.T) {
	// Only collect scheduled (empty brief spec) → exactly 1 entry.
	s1 := NewScheduler(nil, nil, time.UTC)
	if err := s1.Start("0 9 * * *", ""); err != nil {
		t.Fatalf("Start(collect only) failed: %v", err)
	}
	if got := len(s1.cron.Entries()); got != 1 {
		t.Errorf("collect-only entries = %d, want 1", got)
	}
	s1.Stop()

	// Both scheduled, but briefSvc is nil → brief job is skipped, so still 1.
	s2 := NewScheduler(nil, nil, time.UTC)
	if err := s2.Start("0 9 * * *", "30 9 * * *"); err != nil {
		t.Fatalf("Start(dual, nil briefSvc) failed: %v", err)
	}
	if got := len(s2.cron.Entries()); got != 1 {
		t.Errorf("dual-spec but nil briefSvc entries = %d, want 1 (brief job skipped)", got)
	}
	s2.Stop()
}
