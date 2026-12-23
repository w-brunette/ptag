package domain

import "time"

// PlanEnd is the first instant without coverage, at midnight UTC.
func PlanEnd(date string, now time.Time) (*time.Time, error) {
	if date == "gratuito" {
		return nil, nil
	}
	end, err := time.Parse(time.DateOnly, date)
	if err != nil || !end.After(now) {
		return nil, ErrInvalid
	}
	return &end, nil
}

// CanChangePlan rejects stale edits, identical terms and redundant cancellations.
func CanChangePlan(current *time.Time, previous string, next *time.Time, now time.Time) bool {
	version := ""
	if current != nil {
		version = current.UTC().Format(time.DateOnly)
	}
	if previous != version {
		return false
	}
	if next == nil {
		return current != nil && current.After(now)
	}
	return next.After(now) && next.UTC().Format(time.DateOnly) != version
}
