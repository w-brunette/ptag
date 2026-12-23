package postgres

import (
	"context"
	"time"

	"github.com/w-brunette/ptag/src/internal/admin/api"
	"github.com/w-brunette/ptag/src/internal/admin/internal/domain"
	"github.com/w-brunette/ptag/src/internal/admin/internal/repository"
	"gorm.io/gorm"
)

func (s Repository) WithBilling(ctx context.Context, fn func(repository.BillingTx) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(billingTx{Repository: New(tx, s.adminEmail)})
	})
}

type billingTx struct{ Repository }

func (s billingTx) LockOrder(id, txid string) (api.Order, error) {
	var o api.Order
	err := s.db.Raw("SELECT * FROM subscription_orders WHERE customer_id=? AND txid=? AND "+openOrder+" FOR UPDATE", id, txid).Scan(&o).Error
	if err == nil && o.Txid == "" {
		return o, api.ErrConflict
	}
	return o, err
}

func (s billingTx) LockCustomer(id string) (api.Customer, error) {
	var c api.Customer
	err := s.db.Raw("SELECT id, personal_until AS until FROM customers WHERE id=? FOR UPDATE", id).Scan(&c).Error
	if err == nil && c.ID == "" {
		return c, api.ErrMissing
	}
	return c, err
}

func (s billingTx) RenewalDate(id string, months int) (string, error) {
	tx := s.db
	var until string
	// PostgreSQL clamps calendar months at month-end. Preserve any prepaid time.
	if err := tx.Raw(`SELECT to_char(greatest(personal_until AT TIME ZONE 'UTC', (now() AT TIME ZONE 'UTC')::date + 1)
 + make_interval(months => ?), 'YYYY-MM-DD') FROM customers WHERE id=?`, months, id).Scan(&until).Error; err != nil {
		return "", err
	}
	return until, nil
}

func (s billingTx) SettleOrder(txid string, payment int64) error {
	return s.db.Exec("UPDATE subscription_orders SET payment_id=? WHERE txid=?", payment, txid).Error
}

func (s billingTx) SavePlan(actor string, c api.Customer, until *time.Time, notify bool) error {
	tx, id := s.db, c.ID
	if err := tx.Exec("UPDATE customers SET personal_until=?,trial_requested_at=CASE WHEN trial_until IS NOT NULL THEN trial_requested_at END WHERE id=?", until, id).Error; err != nil {
		return err
	}
	var change int64
	if err := tx.Raw("INSERT INTO plan_changes(customer_id,admin_id,previous_until,new_until) VALUES(?,?,?,?) RETURNING id", id, actor, c.Until, until).Scan(&change).Error; err != nil {
		return err
	}
	if !notify {
		return nil
	}
	if until == nil {
		return tx.Exec("INSERT INTO plan_notices(change_id,kind,next_attempt) VALUES(?,'cancelled',now())", change).Error
	}
	if err := tx.Exec("INSERT INTO plan_notices(change_id,kind,next_attempt) VALUES(?,'activated',now())", change).Error; err != nil {
		return err
	}
	if until.After(time.Now().Add(7 * 24 * time.Hour)) {
		return tx.Exec("INSERT INTO plan_notices(change_id,kind,next_attempt) VALUES(?,'expiring',?)", change, until.Add(-7*24*time.Hour)).Error
	}
	return nil
}

func (s Repository) SetUntilByEmail(ctx context.Context, email string, until *time.Time) error {
	result := s.db.WithContext(ctx).Exec("UPDATE customers SET personal_until=? WHERE email=?", until, email)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected != 1 {
		return api.ErrMissing
	}
	return nil
}

func (s Repository) InsertPayment(ctx context.Context, actor, id string, p domain.Payment) (int64, error) {
	var payment int64
	res := s.db.WithContext(ctx).Raw(`INSERT INTO manual_payments(customer_id,admin_id,amount_cents,method,reference,paid_on)
 SELECT id,?::uuid,?,?,?,?::date FROM customers WHERE id=? ON CONFLICT DO NOTHING RETURNING id`, actor, p.AmountCents, p.Method, p.Reference, p.PaidOn, id).Scan(&payment)
	if res.Error != nil {
		return 0, res.Error
	}
	if res.RowsAffected == 0 {
		return 0, api.ErrConflict
	}
	return payment, nil
}
func (s Repository) Void(ctx context.Context, actor, id string, payment int64) error {
	res := s.db.WithContext(ctx).Exec("UPDATE manual_payments SET voided_at=now(),voided_by=? WHERE id=? AND customer_id=? AND voided_at IS NULL", actor, payment, id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return api.ErrMissing
	}
	return nil
}
