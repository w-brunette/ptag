package domain

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

var (
	ErrMovement      = errors.New("invalid movement")
	ErrLoansDisabled = errors.New("loans disabled")
	ErrLoanConflict  = errors.New("loan state changed")
)

type Movement struct {
	Action                       string
	LastID                       int64
	Borrower, Destination, DueOn string
}

func validText(value string, limit int) bool {
	return utf8.ValidString(value) && utf8.RuneCountInString(value) <= limit && !strings.ContainsAny(value, "\x00\r\n")
}

func (v Movement) Normalize() (Movement, error) {
	v.Borrower = strings.TrimSpace(v.Borrower)
	v.Destination = strings.TrimSpace(v.Destination)
	switch v.Action {
	case "retirar":
		if v.LastID < 0 || v.Borrower == "" || !validText(v.Borrower, 120) || !validText(v.Destination, 160) {
			return Movement{}, ErrMovement
		}
		if v.DueOn != "" {
			if _, err := time.Parse("2006-01-02", v.DueOn); err != nil {
				return Movement{}, ErrMovement
			}
		}
	case "devolver":
		if v.LastID <= 0 {
			return Movement{}, ErrMovement
		}
	case "ativar", "desativar":
	default:
		return Movement{}, ErrMovement
	}
	return v, nil
}

// LoanState must be read after locking the tag for the entire change.
type LoanState struct {
	Enabled, Available, Open bool
	LastID                   int64
	Today                    string // Calendar date in São Paulo, YYYY-MM-DD.
}

func (s LoanState) Check(v Movement) error {
	if v.Action == "ativar" {
		return nil
	}
	if !s.Enabled {
		return ErrLoansDisabled
	}
	switch v.Action {
	case "desativar":
		if s.Open {
			return ErrLoanConflict
		}
	case "devolver":
		if !s.Open || v.LastID != s.LastID {
			return ErrLoanConflict
		}
	case "retirar":
		if !s.Available || s.Open || v.LastID != s.LastID {
			return ErrLoanConflict
		}
		if v.DueOn != "" && v.DueOn < s.Today {
			return ErrMovement
		}
	default:
		return ErrMovement
	}
	return nil
}
