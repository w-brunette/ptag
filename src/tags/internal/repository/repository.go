// Package repository defines the storage contracts for tags.
package repository

import (
	"context"
	"time"

	"github.com/w-brunette/ptag/src/tags/internal/domain"
)

type Item struct {
	HasPhoto                     bool
	LostMode                     bool
	Destination                  string
	CheckedOutAt, DueOn          *time.Time
	DaysLate                     int
	LoanUnavailable              bool
	LoansEnabled                 bool
	Borrower                     string
	Overdue                      bool
	PublicID, Model, Description string
	Revision                     int
	Paused                       bool
}
type Event struct {
	At       time.Time
	Revision int
	Reason   string
}
type Plan struct {
	Plus      bool
	StartedAt *time.Time
	DaysLeft  int
	Active    bool
	Until     *time.Time
}
type Options struct{ Lost, NotifyReads, AllowMessages bool }

type Quota struct {
	Remaining int
	Renews    time.Time
}
type Publication struct {
	Number      int
	PublishedAt time.Time
	Description string
}

type Message struct {
	PublicID, Description, Model string
	Revision                     int
	ReadAt                       time.Time
	Body                         string
	SentAt                       time.Time
	Latitude, Longitude          string
}
type Details struct {
	Publications []Publication
	Options
	Plan     Plan
	Quota    Quota
	Messages []Message
	Item
	Current domain.Revision
	History []Event
}
type Edit struct {
	Base      int
	Profile   domain.Revision
	KeepPhoto bool
	Thumbnail []byte
}
type ActivityEvent struct {
	Kind, PublicID, Description, Borrower string
	At                                    time.Time
	Total                                 int
}
type Region struct {
	Lat, Lon string
	Readings int
}
type Activity struct {
	Reads, Checkouts, Returns int
	Recent                    []ActivityEvent
	Regions                   []Region
}

type Owner interface {
	Inbox(context.Context, string, int, int) ([]Message, error)
	Activity(context.Context, string, string) (Activity, error)
	Ledger(context.Context, string, string) (Ledger, error)
	ApplyMovement(context.Context, string, string, domain.Movement) error
	Plan(context.Context, string) (Plan, error)
	Configure(context.Context, string, string, Options) error
	SaveMessage(context.Context, string, string, string, *float64, *float64) error
	CreateQR(context.Context, string, string, string) (string, error)
	CurrentPhoto(context.Context, string, string) ([]byte, error)
	List(context.Context, string) ([]Item, error)
	Details(context.Context, string, string) (Details, error)
	Save(context.Context, string, string, Edit) error
	Pause(context.Context, string, string, bool) error
	Snapshot(context.Context, string, string, int) (domain.Revision, error)
}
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

type Readings interface {
	Find(context.Context, string) (domain.Tag, error)
	Revision(context.Context, string, int) (domain.Revision, error)
	Record(context.Context, Reading) (Receipt, error)
}

type Reading struct {
	TagID    string
	Revision int
	Reason   string
	At       time.Time
}

type Receipt struct {
	Lost      bool
	ReadingID string
}
