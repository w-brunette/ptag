package admin

import (
	"context"
	"crypto/rand"
	"time"

	"github.com/w-brunette/ptag/src/internal/admin/api"
	"github.com/w-brunette/ptag/src/internal/admin/internal/domain"
	"github.com/w-brunette/ptag/src/internal/admin/internal/repository"
)

const Monthly = api.Monthly
const Annual = api.Annual

func (s Service) Order(ctx context.Context, id string) (Order, error) { return s.orders.Order(ctx, id) }

func (s Service) Pending(ctx context.Context, status string, limit, offset int) ([]Order, error) {
	return s.orders.Pending(ctx, status, limit, offset)
}

func (s Service) Subscribe(ctx context.Context, id, period string) error {
	months, amount := 1, Monthly
	switch period {
	case "mensal":
	case "anual":
		months, amount = 12, Annual
	default:
		return ErrInvalid
	}
	return s.orders.CreateOrder(ctx, Order{Txid: rand.Text()[:24], CustomerID: id, Months: months, AmountCents: amount})
}

func (s Service) UpdateOrder(ctx context.Context, id, txid, action string) error {
	return s.orders.UpdateOrder(ctx, id, txid, action)
}

// ConfirmPix records the receipt, extends the account and queues notifications atomically.
func (s Service) ConfirmPix(ctx context.Context, actor, id string, in PixConfirmation) error {
	return s.billing.WithBilling(ctx, func(tx repository.BillingTx) error {
		o, err := tx.LockOrder(id, in.Txid)
		if err != nil {
			return err
		}
		c, err := tx.LockCustomer(id)
		if err != nil {
			return err
		}
		date, err := tx.RenewalDate(id, o.Months)
		if err != nil {
			return err
		}
		until, err := planEnd(date)
		if err != nil {
			return err
		}
		if until == nil || date == c.Version() {
			return ErrConflict
		}
		p, err := domain.NewPayment(o.AmountCents, "Pix", in.Reference, in.PaidOn, time.Now())
		if err != nil {
			return ErrInvalid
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
