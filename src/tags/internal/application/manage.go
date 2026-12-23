package application

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"math"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/w-brunette/ptag/src/tags/internal/domain"
)

var ErrConflict = errors.New("O perfil mudou. Reabra o cadastro para conferir a versão mais recente.")

type Item struct {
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
	StartedAt *time.Time
	DaysLeft  int
	Active    bool
	Until     *time.Time
}
type Options struct{ Lost, NotifyReads, AllowMessages bool }

const MonthlyMessages = 12
const MonthlyReadings = 50

type Quota struct {
	Remaining int
	Renews    time.Time
}
type Message struct {
	Revision            int
	ReadAt              time.Time
	Body                string
	SentAt              time.Time
	Latitude, Longitude string
}
type Details struct {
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

type OwnerRepository interface {
	Activity(context.Context, string, string) (Activity, error)
	Ledger(context.Context, string, string) (Ledger, error)
	ApplyMovement(context.Context, string, string, Movement) error
	Plan(context.Context, string) (Plan, error)
	Configure(context.Context, string, string, Options) error
	SaveMessage(context.Context, string, string, string, *float64, *float64) error
	CreateQR(context.Context, string, string, string) (string, error)
	List(context.Context, string) ([]Item, error)
	Details(context.Context, string, string) (Details, error)
	Save(context.Context, string, string, Edit) error
	Pause(context.Context, string, string, bool) error
	Snapshot(context.Context, string, string, int) (domain.Revision, error)
}
type Manager struct{ OwnerRepository }

func (m Manager) Publish(ctx context.Context, owner, id string, edit Edit) error {
	if err := edit.Profile.Validate(); err != nil {
		return err
	}
	return m.Save(ctx, owner, id, edit)
}

// IssueQR scopes retries of the same form to one tag in the authenticated account.
func (m Manager) IssueQR(ctx context.Context, owner, model, request string) (string, error) {
	if request == "" || len(request) > 64 || (model != "pet" && model != "produto" && model != "outro") {
		return "", domain.ErrInvalid
	}
	sum := sha256.Sum256([]byte(owner + ":" + model + ":" + request))
	return m.CreateQR(ctx, owner, model, hex.EncodeToString(sum[:16]))
}

var UUID = regexp.MustCompile("(?i)^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$")

func (m Manager) Contact(ctx context.Context, publicID, reading, body string, lat, lon *float64) error {
	body = strings.TrimSpace(body)
	if body == "" || !utf8.ValidString(body) || utf8.RuneCountInString(body) > 1000 || strings.ContainsRune(body, 0) {
		return domain.ErrInvalid
	}
	if (lat == nil) != (lon == nil) || lat != nil && (math.IsNaN(*lat) || math.IsNaN(*lon) || math.Abs(*lat) > 90 || math.Abs(*lon) > 180) {
		return domain.ErrInvalid
	}
	if !UUID.MatchString(reading) || !UUID.MatchString(publicID) {
		return ErrUnavailable
	}
	return m.SaveMessage(ctx, publicID, reading, body, lat, lon)
}
