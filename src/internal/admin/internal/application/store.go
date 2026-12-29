// Package application manages manual subscriptions and receipts for authenticated operators.
package application

import (
	"context"
	"strings"
	"time"

	"github.com/w-brunette/ptag/src/internal/admin/api"
	"github.com/w-brunette/ptag/src/internal/admin/internal/domain"
	"github.com/w-brunette/ptag/src/internal/admin/internal/repository"
)

type Service struct {
	reports repository.Reports
	orders  repository.Orders
	trials  repository.Trials
	billing repository.Billing
}

func New(reports repository.Reports, orders repository.Orders, trials repository.Trials, billing repository.Billing) Service {
	return Service{reports: reports, orders: orders, trials: trials, billing: billing}
}

func (s Service) Overview(ctx context.Context, month string) (api.Metrics, error) {
	return s.reports.Overview(ctx, month)
}

func (s Service) Customers(ctx context.Context, q, filter string, offset int) ([]api.Customer, error) {
	return s.reports.Customers(ctx, q, filter, offset)
}

func (s Service) Receipts(ctx context.Context, start, end, search string, offset int) ([]api.CustomerReceipt, error) {
	for _, date := range []string{start, end} {
		if date != "" {
			if _, err := time.Parse(time.DateOnly, date); err != nil || date < "0001-01-01" {
				return nil, api.ErrInvalid
			}
		}
	}
	if (end != "" && start > end) || len(search) > 254 {
		return nil, api.ErrInvalid
	}
	return s.reports.Receipts(ctx, start, end, search, offset)
}

func (s Service) Payments(ctx context.Context, month string, offset int) ([]api.Payment, error) {
	return s.reports.Payments(ctx, month, offset)
}

func (s Service) Details(ctx context.Context, id string) (api.Details, error) {
	return s.reports.Details(ctx, id)
}

func (s Service) Void(ctx context.Context, actor, id string, payment int64) error {
	return s.billing.Void(ctx, actor, id, payment)
}

func (s Service) SetPlan(ctx context.Context, actor, id, previous, date string, notify bool) error {
	until, err := domain.PlanEnd(date, time.Now())
	if err != nil {
		return api.ErrInvalid
	}
	return s.billing.WithBilling(ctx, func(tx repository.BillingTx) error {
		c, err := tx.LockCustomer(id)
		if err != nil {
			return err
		}
		if !domain.CanChangePlan(c.Until, previous, until, time.Now()) {
			return api.ErrConflict
		}
		if !c.Active {
			c.Plus = false
		}
		return tx.SavePlan(actor, c, until, notify)
	})
}

func (s Service) Record(ctx context.Context, actor, id string, in api.PaymentInput) error {
	n, err := domain.Cents(strings.TrimSpace(in.Amount))
	if err != nil {
		return api.ErrInvalid
	}
	p, err := domain.NewPayment(n, in.Method, in.Reference, in.PaidOn, time.Now())
	if err != nil {
		return api.ErrInvalid
	}
	_, err = s.billing.InsertPayment(ctx, actor, id, p)
	return err
}
