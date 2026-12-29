package postgres

import (
	"context"

	"github.com/w-brunette/ptag/src/internal/admin/api"
	"gorm.io/gorm"
)

type Repository struct {
	db         *gorm.DB
	adminEmail string
}

func New(db *gorm.DB, adminEmail string) Repository {
	return Repository{db: db, adminEmail: adminEmail}
}

const customerFields = `c.id,c.email,c.plus,c.personal_until AS until,
 coalesce(c.personal_until>now(),false) AS active,
 coalesce(c.personal_until>now() AND c.trial_until=c.personal_until,false) AS trial,
 coalesce(c.personal_until>now() AND c.personal_until<=now()+interval '7 days',false) AS expiring,
 (SELECT count(*) FROM tags t WHERE t.customer_id=c.id) AS tags`

func (s Repository) Overview(ctx context.Context, month string) (api.Metrics, error) {
	var m api.Metrics
	err := s.db.WithContext(ctx).Raw(`SELECT count(customers.id) AS customers,
 count(*) FILTER (WHERE personal_until>now()) AS personal,
 count(*) FILTER (WHERE personal_until>now() AND personal_until<=now()+interval '7 days') AS expiring,
 (SELECT count(*) FROM plan_changes WHERE is_trial) AS activated_trials,
 (SELECT count(*) FROM plan_changes h WHERE h.is_trial AND `+convertedTrial+`) AS converted_trials,
 (SELECT count(*) FROM tags) AS tags,(SELECT count(*) FROM tag_readings WHERE NOT contact_only) AS reads,
 (SELECT count(*) FROM subscription_orders WHERE `+openOrder+`) AS open_pix,
 (SELECT count(*) FROM subscription_orders WHERE `+openOrder+` AND reported_at IS NOT NULL) AS reported_pix,
 (SELECT coalesce(sum(amount_cents),0) FROM subscription_orders WHERE `+openOrder+` AND reported_at IS NOT NULL) AS reported_amount,
 p.revenue,p.payers,p.confirmed_pix,p.pix_revenue
 FROM customers RIGHT JOIN (
 SELECT coalesce(sum(p.amount_cents),0) AS revenue,count(DISTINCT p.customer_id) AS payers,
 count(o.payment_id) AS confirmed_pix,coalesce(sum(p.amount_cents) FILTER (WHERE o.payment_id IS NOT NULL),0) AS pix_revenue
 FROM manual_payments p LEFT JOIN subscription_orders o ON o.payment_id=p.id
 WHERE voided_at IS NULL AND paid_on>=?::date AND paid_on<?::date+interval '1 month'
 ) p ON customers.email<>? GROUP BY p.revenue,p.payers,p.confirmed_pix,p.pix_revenue`, month, month, s.adminEmail).Scan(&m).Error
	m.Free = m.Customers - m.Personal
	return m, err
}

func (s Repository) Customers(ctx context.Context, q, filter string, offset int) ([]api.Customer, error) {
	where := map[string]string{
		"": "true", "gratuito": "(c.personal_until IS NULL OR c.personal_until<=now())",
		"pessoal":  "c.personal_until>now()",
		"vencendo": "c.personal_until>now() AND c.personal_until<=now()+interval '7 days'",
		"vencido":  "c.personal_until<=now()",
	}
	clause, ok := where[filter]
	if !ok || len(q) > 254 {
		return nil, api.ErrInvalid
	}
	var rows []api.Customer
	err := s.db.WithContext(ctx).Raw("SELECT "+customerFields+" FROM customers c WHERE "+clause+`
 AND c.email<>? AND strpos(lower(c.email),lower(?))>0 ORDER BY expiring DESC,c.personal_until NULLS LAST,c.email LIMIT ? OFFSET ?`, s.adminEmail, q, api.PageSize+1, offset).Scan(&rows).Error
	return rows, err
}

func (s Repository) Receipts(ctx context.Context, start, end, search string, offset int) ([]api.CustomerReceipt, error) {
	var rows []api.CustomerReceipt
	err := s.db.WithContext(ctx).Raw(`
 SELECT c.id,c.email,count(*) AS payments,sum(p.amount_cents) AS amount,
        sum(sum(p.amount_cents)) OVER ()::bigint AS total
 FROM manual_payments p JOIN customers c ON c.id=p.customer_id
 WHERE p.voided_at IS NULL AND strpos(lower(c.email),lower(?))>0
   AND p.paid_on BETWEEN coalesce(nullif(?,'')::date,'-infinity'::date)
                     AND coalesce(nullif(?,'')::date,'infinity'::date)
 GROUP BY c.id,c.email ORDER BY amount DESC,c.email,c.id LIMIT ? OFFSET ?`,
		search, start, end, api.PageSize+1, offset).Scan(&rows).Error
	return rows, err
}

const paymentFields = `SELECT p.id,p.customer_id,c.email,p.paid_on,p.amount_cents,p.method,p.reference,p.voided_at,
 a.email AS admin,v.email AS voided_by FROM manual_payments p
 JOIN customers c ON c.id=p.customer_id JOIN customers a ON a.id=p.admin_id LEFT JOIN customers v ON v.id=p.voided_by `

func (s Repository) Payments(ctx context.Context, month string, offset int) ([]api.Payment, error) {
	var rows []api.Payment
	err := s.db.WithContext(ctx).Raw(paymentFields+`WHERE p.paid_on>=?::date AND p.paid_on<?::date+interval '1 month'
 ORDER BY p.paid_on DESC,p.id DESC LIMIT ? OFFSET ?`, month, month, api.PageSize+1, offset).Scan(&rows).Error
	return rows, err
}

func (s Repository) Details(ctx context.Context, id string) (api.Details, error) {
	db := s.db.WithContext(ctx)
	var d api.Details
	if err := db.Raw("SELECT "+customerFields+" FROM customers c WHERE c.id=?", id).Scan(&d.Customer).Error; err != nil {
		return d, err
	}
	if d.ID == "" {
		return d, api.ErrMissing
	}
	if err := db.Raw(`SELECT t.public_id,t.model,t.paused,v.description,
 (SELECT count(*) FROM tag_readings r WHERE NOT r.contact_only AND r.tag_id=t.id) AS reads
 FROM tags t LEFT JOIN tag_revisions v ON (v.tag_id,v.number)=(t.id,t.current_revision)
 WHERE t.customer_id=? ORDER BY t.issued_at DESC`, id).Scan(&d.Items).Error; err != nil {
		return d, err
	}
	if err := db.Raw(paymentFields+" WHERE p.customer_id=? ORDER BY p.paid_on DESC,p.id DESC LIMIT 25", id).Scan(&d.Payments).Error; err != nil {
		return d, err
	}
	err := db.Raw(`SELECT c.email AS admin,h.is_trial,h.plus,h.changed_at,h.previous_until,h.new_until FROM plan_changes h
 JOIN customers c ON c.id=h.admin_id WHERE h.customer_id=? ORDER BY h.id DESC LIMIT 25`, id).Scan(&d.Changes).Error
	return d, err
}
