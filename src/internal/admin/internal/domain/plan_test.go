package domain

import (
	"testing"
	"time"
)

func TestPlanChanges(t *testing.T) {
	now := time.Date(2026, 12, 23, 0, 0, 0, 0, time.UTC)
	if _, err := PlanEnd("2026-12-23", now); err == nil {
		t.Fatal("accepted expired plan")
	}
	end, err := PlanEnd("2027-01-01", now)
	if err != nil || end == nil || !CanChangePlan(nil, "", end, now) {
		t.Fatal("activation", err)
	}
	free, err := PlanEnd("gratuito", now)
	if err != nil || free != nil || !CanChangePlan(end, "2027-01-01", free, now) {
		t.Fatal("cancellation", err)
	}
	if CanChangePlan(end, "", free, now) || CanChangePlan(end, "2027-01-01", end, now) || CanChangePlan(nil, "", free, now) {
		t.Fatal("stale or redundant change")
	}
}
