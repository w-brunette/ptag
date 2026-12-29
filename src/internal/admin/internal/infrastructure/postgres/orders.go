package postgres

import (
	"context"

	"github.com/w-brunette/ptag/src/internal/admin/api"
)

const openOrder = "cancelled_at IS NULL AND payment_id IS NULL"

func (s Repository) Order(ctx context.Context, id string) (api.Order, error) {
	var o api.Order
	err := s.db.WithContext(ctx).Raw("SELECT * FROM subscription_orders WHERE customer_id=? AND "+openOrder, id).Scan(&o).Error
	return o, err
}

func (s Repository) Pending(ctx context.Context, status string, limit, offset int) ([]api.Order, error) {
	condition := openOrder
	switch status {
	case "":
	case "conferir":
		condition += " AND reported_at IS NOT NULL"
	case "aguardando":
		condition += " AND reported_at IS NULL"
	default:
		return nil, api.ErrInvalid
	}
	var orders []api.Order
	err := s.db.WithContext(ctx).Raw(`SELECT o.*, c.email FROM subscription_orders o JOIN customers c ON c.id=o.customer_id
 WHERE `+condition+` ORDER BY reported_at NULLS LAST, created_at, txid LIMIT ? OFFSET ?`, limit, offset).Scan(&orders).Error
	return orders, err
}

func (s Repository) CreateOrder(ctx context.Context, order api.Order) error {
	return s.db.WithContext(ctx).Exec(`INSERT INTO subscription_orders(txid,customer_id,months,amount_cents,plus)
 VALUES(?,?,?,?,?) ON CONFLICT (customer_id) WHERE `+openOrder+` DO NOTHING`, order.Txid, order.CustomerID, order.Months, order.AmountCents, order.Plus).Error
}

func (s Repository) UpdateOrder(ctx context.Context, id, txid, action string) error {
	update := "reported_at=now()"
	condition := "reported_at IS NULL"
	switch action {
	case "informar":
	case "corrigir":
		update = "reported_at=NULL"
		condition = "reported_at IS NOT NULL"
	case "cancelar":
		update = "cancelled_at=now()"
	default:
		return api.ErrInvalid
	}
	r := s.db.WithContext(ctx).Exec("UPDATE subscription_orders SET "+update+" WHERE customer_id=? AND txid=? AND "+condition+" AND "+openOrder, id, txid)
	if r.Error != nil {
		return r.Error
	}
	if r.RowsAffected == 0 {
		return api.ErrMissing
	}
	return nil
}
