package app

import (
	"context"
	"testing"
	"time"

	"github.com/ejina/esd/internal/domain"
)

// TestOverdueInspectionEscalatesAfterShiftEnd checks that an inspection whose
// results were never filled is escalated to the duty chief once the shift has
// ended — both for a task the inspector had already started on site and for a
// task that was never started.
func TestOverdueInspectionEscalatesAfterShiftEnd(t *testing.T) {
	svc, st, _, _ := newTestService(t)
	if _, err := svc.RegisterCabin("cabin-overdue", "zone-OV"); err != nil {
		t.Fatalf("register cabin: %v", err)
	}
	if err := svc.AcquirePermission(context.Background(), "cabin-overdue", "inspector-1"); err != nil {
		t.Fatalf("acquire permission: %v", err)
	}

	started, err := svc.AssignInspection("cabin-overdue", "zone-OV", "inspector-1")
	if err != nil {
		t.Fatalf("assign started task: %v", err)
	}
	if err := svc.StartInspection(started.ID, "inspector-1"); err != nil {
		t.Fatalf("start inspection: %v", err)
	}
	untouched, err := svc.AssignInspection("cabin-overdue", "zone-OV", "inspector-2")
	if err != nil {
		t.Fatalf("assign untouched task: %v", err)
	}

	// The shift lasts 8h; move past its end without filling any results.
	advanceClock(svc, 8*time.Hour+5*time.Minute)

	worker := NewEscalationWorker(svc, time.Millisecond)
	worker.SetClock(svc.now)
	escalated, _ := worker.CheckOnce(context.Background())
	if escalated != 2 {
		t.Errorf("escalated inspections = %d, want 2", escalated)
	}

	got, err := st.GetInspection(started.ID)
	if err != nil {
		t.Fatalf("read started task: %v", err)
	}
	if got.Status != domain.InspectionEscalated {
		t.Errorf("started-but-unfilled task status = %s, want escalated", got.Status)
	}
	if got.EscalatedTo != "duty_chief" {
		t.Errorf("started-but-unfilled task escalated_to = %q, want duty_chief", got.EscalatedTo)
	}
	if got.EscalatedAt == nil {
		t.Errorf("started-but-unfilled task escalated_at must be recorded")
	}

	untouchedGot, err := st.GetInspection(untouched.ID)
	if err != nil {
		t.Fatalf("read untouched task: %v", err)
	}
	if untouchedGot.Status != domain.InspectionEscalated {
		t.Errorf("never-started task status = %s, want escalated", untouchedGot.Status)
	}
}
