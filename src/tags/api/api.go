// Package api defines the tags contract consumed by HTTP handlers.
package api

import (
	"context"
	"errors"
	"regexp"
	"time"
)

var (
	ErrTagLimit     = errors.New("Limite de tags atingido. O gratuito inclui 3 tags, o Proteção, 20 e o Proteção Plus, 100. Tags pausadas também contam.")
	ErrUnavailable  = errors.New("profile unavailable")
	ErrInvalid      = errors.New("Confira a descrição, os campos e os tipos de dados.")
	ErrFieldLimit   = errors.New("Cada tag permite até 10 campos dinâmicos.")
	ErrPublicFields = errors.New("O plano grátis permite mostrar apenas um campo adicional por tag. Para mostrar mais, assine o plano Proteção.")
	ErrPhoto        = errors.New("Use PNG ou JPEG de até 5 MB e 32 megapixels.")
	ErrConflict     = errors.New("O perfil mudou. Reabra o cadastro para conferir a versão mais recente.")
)

const MaxFields = 10
const MonthlyReadings = 50
const AccountMonthlyReadings = 1000
const PlusMonthlyReadings = 5000

var uuid = regexp.MustCompile("(?i)^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$")

func ValidID(id string) bool { return uuid.MatchString(id) }

type Service interface {
	Inbox(ctx context.Context, owner string, offset, limit int) ([]Message, error)
	Read(ctx context.Context, id string) (Profile, error)
	Publish(ctx context.Context, owner, id string, edit Edit) error
	IssueQR(ctx context.Context, owner, model, request string) (string, error)
	Move(ctx context.Context, owner, id string, v Movement) error
	Contact(ctx context.Context, id, reading, body string, lat, lon *float64) error
	Configure(ctx context.Context, owner, id string, o Options) error
	Pause(ctx context.Context, owner, id string, paused bool) error
	CurrentPhoto(context.Context, string, string) ([]byte, error)
	List(ctx context.Context, owner string) ([]Item, error)
	Plan(ctx context.Context, owner string) (Plan, error)
	Ledger(ctx context.Context, owner, id string) (Ledger, error)
	Activity(ctx context.Context, owner, id string) (Activity, error)
	Details(ctx context.Context, owner, id string) (Details, error)
	Snapshot(ctx context.Context, owner, id string, n int) (Revision, error)
}

// Profile is the public projection. Private fields are never part of this view.
type Profile struct {
	LoansEnabled, Lost  bool
	ReadingID, PublicID string
	Photo               []byte
	Description         string
	Fields              []PublicField
}

type PublicField struct{ Label, Kind, Value string }

// Revision is the editable data exchanged with the owner.
type Revision struct {
	Photo       []byte
	Description string
	Fields      []Field
}

type Field struct {
	Label, Kind, Value string
	Public             bool
}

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
	Current Revision
	History []Event
}

type Edit struct {
	Base      int
	Profile   Revision
	KeepPhoto bool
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

func (a Activity) Unlocated() int {
	n := a.Reads
	for _, region := range a.Regions {
		n -= region.Readings
	}
	return n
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

type Movement struct {
	Action                       string
	LastID                       int64
	Borrower, Destination, DueOn string
}
