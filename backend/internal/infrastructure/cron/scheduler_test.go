package cron

import (
	"testing"
)

// TestScheduler_NewScheduler verifies the new dual-service constructor.
func TestScheduler_NewScheduler(t *testing.T) {
	s := NewScheduler(nil, nil)
	if s == nil {
		t.Fatal("NewScheduler(nil, nil) = nil, want non-nil")
	}
}

// TestScheduler_StartStop verifies Start and Stop lifecycle.
func TestScheduler_StartStop(t *testing.T) {
	s := NewScheduler(nil, nil)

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
	s := NewScheduler(nil, nil)

	err := s.Start("bad-spec", "")
	if err == nil {
		t.Error("Start(bad-spec, \"\") = nil, want error")
	}
}

// TestScheduler_DualJobs verifies that both collect and brief jobs register.
func TestScheduler_DualJobs(t *testing.T) {
	s := NewScheduler(nil, nil)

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
	s := NewScheduler(nil, nil)

	if err := s.Start("0 9 * * *", ""); err != nil {
		t.Fatalf("Start() with nil briefSvc and empty briefSpec: %v", err)
	}

	s.Stop()
}
