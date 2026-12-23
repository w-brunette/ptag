package application

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"math"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/w-brunette/ptag/src/tags/api"
	"github.com/w-brunette/ptag/src/tags/internal/domain"
)

var ErrConflict = api.ErrConflict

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
const MonthlyReadings = api.MonthlyReadings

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
type Manager struct{ repo OwnerRepository }

func NewManager(repo OwnerRepository) Manager { return Manager{repo: repo} }

func (m Manager) Snapshot(ctx context.Context, owner, id string, n int) (domain.Revision, error) {
	v, err := m.repo.Snapshot(ctx, owner, id, n)
	if err != nil {
		return domain.Revision{}, err
	}
	v.Fields = v.PublicFields()
	return v, nil
}

func (m Manager) Configure(ctx context.Context, owner, id string, o Options) error {
	return m.repo.Configure(ctx, owner, id, o)
}

func (m Manager) Pause(ctx context.Context, owner, id string, paused bool) error {
	return m.repo.Pause(ctx, owner, id, paused)
}

func (m Manager) List(ctx context.Context, owner string) ([]Item, error) {
	return m.repo.List(ctx, owner)
}

func (m Manager) Plan(ctx context.Context, owner string) (Plan, error) {
	return m.repo.Plan(ctx, owner)
}

func (m Manager) Details(ctx context.Context, owner, id string) (Details, error) {
	return m.repo.Details(ctx, owner, id)
}

func (m Manager) Activity(ctx context.Context, owner, id string) (Activity, error) {
	return m.repo.Activity(ctx, owner, id)
}

func (m Manager) Ledger(ctx context.Context, owner, id string) (Ledger, error) {
	return m.repo.Ledger(ctx, owner, id)
}

func (m Manager) Publish(ctx context.Context, owner, id string, edit Edit) error {
	if err := edit.Profile.Validate(); err != nil {
		if err == domain.ErrPhoto {
			return api.ErrPhoto
		}
		return api.ErrInvalid
	}
	return m.repo.Save(ctx, owner, id, edit)
}

// IssueQR scopes retries of the same form to one tag in the authenticated account.
func (m Manager) IssueQR(ctx context.Context, owner, model, request string) (string, error) {
	if request == "" || len(request) > 64 || !domain.ValidModel(model) {
		return "", api.ErrInvalid
	}
	sum := sha256.Sum256([]byte(owner + ":" + model + ":" + request))
	return m.repo.CreateQR(ctx, owner, model, hex.EncodeToString(sum[:16]))
}

func (m Manager) Contact(ctx context.Context, publicID, reading, body string, lat, lon *float64) error {
	body = strings.TrimSpace(body)
	if body == "" || !utf8.ValidString(body) || utf8.RuneCountInString(body) > 1000 || strings.ContainsRune(body, 0) {
		return api.ErrInvalid
	}
	if (lat == nil) != (lon == nil) || lat != nil && (math.IsNaN(*lat) || math.IsNaN(*lon) || math.Abs(*lat) > 90 || math.Abs(*lon) > 180) {
		return api.ErrInvalid
	}
	if !api.ValidID(reading) || !api.ValidID(publicID) {
		return ErrUnavailable
	}
	return m.repo.SaveMessage(ctx, publicID, reading, body, lat, lon)
}
