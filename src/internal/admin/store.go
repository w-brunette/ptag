// Package admin manages manual subscriptions and receipts for authenticated operators.
package admin

import (
	"context"
	"strings"
	"time"

	"github.com/w-brunette/ptag/src/internal/admin/api"
	"github.com/w-brunette/ptag/src/internal/admin/internal/domain"
	"github.com/w-brunette/ptag/src/internal/admin/internal/repository"
)

var (
	ErrMissing  = api.ErrMissing
	ErrInvalid  = api.ErrInvalid
	ErrConflict = api.ErrConflict
)

type Service struct {
	reports repository.Reports
	orders  repository.Orders
	trials  repository.Trials
	billing repository.Billing
}

func (s Service) Overview(ctx context.Context, month string) (Metrics, error) {
	return s.reports.Overview(ctx, month)
}

func (s Service) Customers(ctx context.Context, q, filter string, offset int) ([]Customer, error) {
	return s.reports.Customers(ctx, q, filter, offset)
}

func (s Service) Receipts(ctx context.Context, start, end, search string, offset int) ([]CustomerReceipt, error) {
	for _, date := range []string{start, end} {
		if date != "" {
			if _, err := time.Parse(time.DateOnly, date); err != nil || date < "0001-01-01" {
				return nil, ErrInvalid
			}
		}
	}
	if (end != "" && start > end) || len(search) > 254 {
		return nil, ErrInvalid
	}
	return s.reports.Receipts(ctx, start, end, search, offset)
}

func (s Service) Payments(ctx context.Context, month string, offset int) ([]Payment, error) {
	return s.reports.Payments(ctx, month, offset)
}

func (s Service) Details(ctx context.Context, id string) (Details, error) {
	return s.reports.Details(ctx, id)
}

func (s Service) Void(ctx context.Context, actor, id string, payment int64) error {
	return s.billing.Void(ctx, actor, id, payment)
}

func planEnd(date string) (*time.Time, error) {
	if date == "gratuito" {
		return nil, nil
	}
	t, err := time.Parse(time.DateOnly, date)
	if err != nil || !t.After(time.Now()) {
		return nil, ErrInvalid
	}
	return &t, nil
}

// PlanOperator preserves the terminal command's idempotent update without panel notices.
type PlanOperator struct{ plans repository.PlanOperator }

func (o PlanOperator) SetPlan(ctx context.Context, email, date string) error {
	until, err := planEnd(date)
	if err != nil {
		return err
	}
	return o.plans.SetUntilByEmail(ctx, strings.ToLower(strings.TrimSpace(email)), until)
}

func (s Service) SetPlan(ctx context.Context, actor, id, previous, date string, notify bool) error {
	until, err := planEnd(date)
	if err != nil {
		return err
	}
	return s.billing.WithBilling(ctx, func(tx repository.BillingTx) error {
		c, err := tx.LockCustomer(id)
		if err != nil {
			return err
		}
		if previous != c.Version() || date == previous || until == nil && (c.Until == nil || !c.Until.After(time.Now())) {
			return ErrConflict
		}
		return tx.SavePlan(actor, c, until, notify)
	})
}

func (s Service) Record(ctx context.Context, actor, id string, in PaymentInput) error {
	n, err := domain.Cents(strings.TrimSpace(in.Amount))
	if err != nil {
		return ErrInvalid
	}
	p, err := domain.NewPayment(n, in.Method, in.Reference, in.PaidOn, time.Now())
	if err != nil {
		return ErrInvalid
	}
	_, err = s.billing.InsertPayment(ctx, actor, id, p)
	return err
}
