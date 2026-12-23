package domain

import "testing"

func TestLoanTransitions(t *testing.T) {
	ready := LoanState{Enabled: true, Available: true, LastID: 3, Today: "2026-12-23"}
	open := ready
	open.Open = true
	paused := open
	paused.Available = false
	for _, tc := range []struct {
		name   string
		state  LoanState
		action string
		last   int64
		due    string
		want   error
	}{
		{"enable", LoanState{}, "ativar", 0, "", nil},
		{"disabled", LoanState{}, "retirar", 0, "", ErrLoansDisabled},
		{"due today", ready, "retirar", 3, ready.Today, nil},
		{"past due", ready, "retirar", 3, "2026-12-22", ErrMovement},
		{"stale checkout", ready, "retirar", 2, "", ErrLoanConflict},
		{"duplicate checkout", open, "retirar", 3, "", ErrLoanConflict},
		{"disable with loan", open, "desativar", 0, "", ErrLoanConflict},
		{"stale return", open, "devolver", 2, "", ErrLoanConflict},
		{"return when paused", paused, "devolver", 3, "", nil},
		{"duplicate return", ready, "devolver", 3, "", ErrLoanConflict},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m, err := (Movement{Action: tc.action, LastID: tc.last, DueOn: tc.due, Borrower: " Ana "}).Normalize()
			if err != nil || m.Borrower != "Ana" {
				t.Fatal(m, err)
			}
			if got := tc.state.Check(m); got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}
