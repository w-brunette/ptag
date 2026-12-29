package application

import (
	"context"
	"crypto/rand"
	"time"

	"github.com/w-brunette/ptag/src/internal/admin/api"
	"github.com/w-brunette/ptag/src/internal/admin/internal/domain"
	"github.com/w-brunette/ptag/src/internal/admin/internal/repository"
)

func (s Service) Order(ctx context.Context, id string) (api.Order, error) {
	return s.orders.Order(ctx, id)
}

func (s Service) Pending(ctx context.Context, status string, limit, offset int) ([]api.Order, error) {
	return s.orders.Pending(ctx, status, limit, offset)
}

func (s Service) Subscribe(ctx context.Context, id, period string) error {
	price := api.Annual
	if period == "anual-plus" {
		price = api.AnnualPlus
	} else if period != "anual" {
		return api.ErrInvalid
	}
	return s.orders.CreateOrder(ctx, api.Order{Txid: rand.Text()[:24], CustomerID: id, Months: 12, AmountCents: price, Plus: period == "anual-plus"})
}

func (s Service) UpdateOrder(ctx context.Context, id, txid, action string) error {
	return s.orders.UpdateOrder(ctx, id, txid, action)
}

// ConfirmPix records the receipt, extends the account and queues notifications atomically.
func (s Service) ConfirmPix(ctx context.Context, actor, id string, in api.PixConfirmation) error {
	return s.billing.WithBilling(ctx, func(tx repository.BillingTx) error {
		o, err := tx.LockOrder(id, in.Txid)
		if err != nil {
			return err
		}
		c, err := tx.LockCustomer(id)
		if err != nil {
			return err
		}
		if c.Active && c.Plus && !o.Plus {
			return api.ErrConflict
		}
		c.Plus = o.Plus
		date, err := tx.RenewalDate(id, o.Months)
		if err != nil {
			return err
		}
		until, err := domain.PlanEnd(date, time.Now())
		if err != nil {
			return api.ErrInvalid
		}
		if until == nil || !domain.CanChangePlan(c.Until, c.Version(), until, time.Now()) {
			return api.ErrConflict
		}
		p, err := domain.NewPayment(o.AmountCents, "Pix", in.Reference, in.PaidOn, time.Now())
		if err != nil {
			return api.ErrInvalid
		}
		payment, err := tx.InsertPayment(ctx, actor, id, p)
		if err != nil {
			return err
		}
		if err = tx.SavePlan(actor, c, until, true); err != nil {
			return err
		}
		return tx.SettleOrder(in.Txid, payment)
	})
}
