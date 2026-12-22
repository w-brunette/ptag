package application

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/w-brunette/ptag/src/internal/tags/internal/domain"
)

type Loan struct {
	ID                    int64
	Borrower, Destination string
	CheckedOutAt          time.Time
	ReturnedAt            *time.Time
	DueOn                 *time.Time
	Overdue               bool
}

type Ledger struct {
	PublicID, Description string
	Enabled, Available    bool
	Current               *Loan
	History               []Loan
	LastID                int64
}

type Movement struct {
	Action                       string
	LastID                       int64
	Borrower, Destination, DueOn string
}

func validText(value string, limit int) bool {
	return utf8.ValidString(value) && utf8.RuneCountInString(value) <= limit && !strings.ContainsAny(value, "\x00\r\n")
}

func (m Manager) Move(ctx context.Context, actor, id string, v Movement) error {
	if !UUID.MatchString(id) {
		return ErrUnavailable
	}
	v.Borrower = strings.TrimSpace(v.Borrower)
	v.Destination = strings.TrimSpace(v.Destination)
	switch v.Action {
	case "retirar":
		if v.LastID < 0 || v.Borrower == "" || !validText(v.Borrower, 120) || !validText(v.Destination, 160) {
			return domain.ErrInvalid
		}
		if v.DueOn != "" {
			if _, err := time.Parse("2006-01-02", v.DueOn); err != nil {
				return domain.ErrInvalid
			}
		}
	case "devolver":
		if v.LastID <= 0 {
			return domain.ErrInvalid
		}
	case "ativar", "desativar":
	default:
		return domain.ErrInvalid
	}
	return m.ApplyMovement(ctx, actor, id, v)
}
