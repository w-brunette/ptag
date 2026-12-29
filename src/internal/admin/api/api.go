// Package api defines the admin contract consumed by HTTP handlers.
package api

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"
)

var (
	ErrMissing  = errors.New("cliente ou registro não encontrado")
	ErrInvalid  = errors.New("confira os dados informados")
	ErrConflict = errors.New("dados alterados ou referência já utilizada")
)

const PageSize = 25

type Service interface {
	Overview(ctx context.Context, month string) (Metrics, error)
	Customers(ctx context.Context, q, filter string, offset int) ([]Customer, error)
	Receipts(ctx context.Context, start, end, search string, offset int) ([]CustomerReceipt, error)
	Payments(ctx context.Context, month string, offset int) ([]Payment, error)
	Details(ctx context.Context, id string) (Details, error)
	SetPlan(ctx context.Context, actor, id, previous, date string, notify bool) error
	Record(ctx context.Context, actor, id string, in PaymentInput) error
	Void(ctx context.Context, actor, id string, payment int64) error
	Order(ctx context.Context, id string) (Order, error)
	Pending(ctx context.Context, status string, limit, offset int) ([]Order, error)
	Subscribe(ctx context.Context, id, period string) error
	UpdateOrder(ctx context.Context, id, txid, action string) error
	ConfirmPix(ctx context.Context, actor, id string, in PixConfirmation) error
	ActivateTrial(ctx context.Context, id string) error
	ListTrials(ctx context.Context, offset int) ([]Trial, error)
}

type Metrics struct {
	ActivatedTrials, ConvertedTrials                                  int64
	OpenPix, ReportedPix, ReportedAmount, ConfirmedPix, PixRevenue    int64
	Customers, Free, Personal, Expiring, Payers, Tags, Reads, Revenue int64
}

func (m Metrics) AwaitingPix() int64 { return m.OpenPix - m.ReportedPix }

type Customer struct {
	Plus                    bool
	ID, Email               string
	Until                   *time.Time
	Active, Expiring, Trial bool
	Tags                    int
}
type Tag struct {
	PublicID, Model, Description string
	Paused                       bool
	Reads                        int64
}
type Payment struct {
	ID, AmountCents                                       int64
	Email, CustomerID, Method, Reference, Admin, VoidedBy string
	PaidOn                                                time.Time
	VoidedAt                                              *time.Time
}
type Change struct {
	Plus                    bool
	IsTrial                 bool
	Admin                   string
	ChangedAt               time.Time
	PreviousUntil, NewUntil *time.Time
}
type Details struct {
	Customer
	Items    []Tag
	Payments []Payment
	Changes  []Change
}

type CustomerReceipt struct {
	ID, Email               string
	Payments, Amount, Total int64
}

func (c Customer) Version() string {
	if c.Until == nil {
		return ""
	}
	return c.Until.UTC().Format("2006-01-02")
}

func BRL(n int64) string {
	whole := strconv.FormatInt(n/100, 10)
	for i := len(whole) - 3; i > 0; i -= 3 {
		whole = whole[:i] + "." + whole[i:]
	}
	return fmt.Sprintf("R$ %s,%02d", whole, n%100)
}

type PaymentInput struct {
	Amount, Method, Reference, PaidOn string
}

const Annual int64 = 5990
const AnnualPlus int64 = 16900

type Order struct {
	Plus                    bool
	Txid, CustomerID, Email string
	Months                  int
	AmountCents             int64
	CreatedAt               time.Time
	ReportedAt              *time.Time
}

type PixConfirmation struct{ Txid, Reference, PaidOn string }

type Trial struct {
	ID, Email   string
	ActivatedAt time.Time
	Converted   bool
}
