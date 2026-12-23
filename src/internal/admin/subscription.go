package admin

import (
	"context"
	"crypto/rand"
	"time"

	"gorm.io/gorm"
)

const (
	Monthly int64 = 990
	Annual  int64 = 9990
)

type Order struct {
	Txid, CustomerID, Email string
	Months                  int
	AmountCents             int64
	CreatedAt               time.Time
	ReportedAt              *time.Time
}

const openOrder = "cancelled_at IS NULL AND payment_id IS NULL"

func (s Store) Order(ctx context.Context, id string) (Order, error) {
	var o Order
	err := s.DB.WithContext(ctx).Raw("SELECT * FROM subscription_orders WHERE customer_id=? AND "+openOrder, id).Scan(&o).Error
	return o, err
}

func (s Store) Pending(ctx context.Context, status string, limit, offset int) ([]Order, error) {
	condition := openOrder
	switch status {
	case "":
	case "conferir":
		condition += " AND reported_at IS NOT NULL"
	case "aguardando":
		condition += " AND reported_at IS NULL"
	default:
		return nil, ErrInvalid
	}
	var orders []Order
	err := s.DB.WithContext(ctx).Raw(`SELECT o.*, c.email FROM subscription_orders o JOIN customers c ON c.id=o.customer_id
 WHERE `+condition+` ORDER BY reported_at NULLS LAST, created_at, txid LIMIT ? OFFSET ?`, limit, offset).Scan(&orders).Error
	return orders, err
}

func (s Store) Subscribe(ctx context.Context, id, period string) error {
	months, amount := 1, Monthly
	switch period {
	case "mensal":
	case "anual":
		months, amount = 12, Annual
	default:
		return ErrInvalid
	}
	return s.DB.WithContext(ctx).Exec(`INSERT INTO subscription_orders(txid,customer_id,months,amount_cents)
 VALUES(?,?,?,?) ON CONFLICT (customer_id) WHERE `+openOrder+` DO NOTHING`, rand.Text()[:24], id, months, amount).Error
}

func (s Store) UpdateOrder(ctx context.Context, id, txid, action string) error {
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
		return ErrInvalid
	}
	r := s.DB.WithContext(ctx).Exec("UPDATE subscription_orders SET "+update+" WHERE customer_id=? AND txid=? AND "+condition+" AND "+openOrder, id, txid)
	if r.Error != nil {
		return r.Error
	}
	if r.RowsAffected == 0 {
		return ErrMissing
	}
	return nil
}

// ConfirmPix records the receipt, extends the account and queues notifications atomically.
func (s Store) ConfirmPix(ctx context.Context, actor, id, txid, ref, date, today string) error {
	return s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var o Order
		if err := tx.Raw("SELECT * FROM subscription_orders WHERE customer_id=? AND txid=? AND "+openOrder+" FOR UPDATE", id, txid).Scan(&o).Error; err != nil {
			return err
		}
		if o.Txid == "" {
			return ErrConflict
		}
		var c Customer
		if err := tx.Raw("SELECT id, personal_until AS until FROM customers WHERE id=? FOR UPDATE", id).Scan(&c).Error; err != nil {
			return err
		}
		var until string
		// PostgreSQL clamps calendar months at month-end. Preserve any prepaid time.
		if err := tx.Raw(`SELECT to_char(greatest(personal_until AT TIME ZONE 'UTC', (now() AT TIME ZONE 'UTC')::date + 1)
 + make_interval(months => ?), 'YYYY-MM-DD') FROM customers WHERE id=?`, o.Months, id).Scan(&until).Error; err != nil {
			return err
		}
		store := Store{DB: tx}

		payment, err := store.record(ctx, actor, id, o.AmountCents, "Pix", ref, date, today)
		if err != nil {
			return err
		}
		if err = store.SetPlan(ctx, actor, id, c.Version(), until, true); err != nil {
			return err
		}
		return tx.Exec("UPDATE subscription_orders SET payment_id=? WHERE txid=?", payment, txid).Error
	})
}
