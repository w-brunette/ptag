// Package views contains presentation data. It depends only on public contracts.
package views

import (
	"html/template"
	"time"
	_ "time/tzdata"

	access "github.com/w-brunette/ptag/src/internal/access/api"
	admin "github.com/w-brunette/ptag/src/internal/admin/api"
	tags "github.com/w-brunette/ptag/src/tags/api"
)

var SaoPaulo = func() *time.Location {
	zone, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		panic(err)
	}
	return zone
}()

type Session struct {
	SignedIn, ProtectionActive         bool
	ActingID, ActingEmail, DisplayName string
	TrialAvailable, TrialPending       bool
	TrialUntil                         *time.Time
}

func SessionFor(value any) Session {
	c, ok := value.(access.Customer)
	s := Session{SignedIn: ok, ProtectionActive: c.ProtectionActive, DisplayName: c.DisplayName,
		TrialAvailable: c.TrialAvailable, TrialPending: c.TrialPending, TrialUntil: c.TrialUntil}
	if c.Impersonating() {
		s.ActingID = c.ID
		s.ActingEmail = c.Email
	}
	return s
}

type Auth struct {
	Code, Email, Message string
	Local                bool
}

type Checkout struct {
	Enabled         bool
	Order           admin.Order
	Code, Recipient string
	QR              template.URL
}

type Subscription struct {
	Session
	Plan     tags.Plan
	Checkout Checkout
}

func (Subscription) IsDashboard() bool { return false }

type Dashboard struct {
	Subscription
	Items    []tags.Item
	Activity Activity
	Message  string
}

func (Dashboard) IsDashboard() bool { return true }
