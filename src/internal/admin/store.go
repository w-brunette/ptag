// Package admin manages manual subscriptions and receipts for authenticated operators.
package admin

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"gorm.io/gorm"
)

var (
	ErrMissing  = errors.New("cliente ou registro não encontrado")
	ErrInvalid  = errors.New("confira os dados informados")
	ErrConflict = errors.New("dados alterados ou referência já utilizada")
)

type Store struct {
	DB         *gorm.DB
	AdminEmail string
}

type Metrics struct {
	PendingTrials                                                     int64
	OpenPix, ReportedPix, ReportedAmount, ConfirmedPix, PixRevenue    int64
	Customers, Free, Personal, Expiring, Payers, Tags, Reads, Revenue int64
}

func (m Metrics) AwaitingPix() int64 { return m.OpenPix - m.ReportedPix }

type Customer struct {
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

const customerFields = `c.id,c.email,c.personal_until AS until,
 coalesce(c.personal_until>now(),false) AS active,
 coalesce(c.personal_until>now() AND c.trial_until=c.personal_until,false) AS trial,
 coalesce(c.personal_until>now() AND c.personal_until<=now()+interval '7 days',false) AS expiring,
 (SELECT count(*) FROM tags t WHERE t.customer_id=c.id) AS tags`

func (s Store) Overview(ctx context.Context, month string) (Metrics, error) {
	var m Metrics
	err := s.DB.WithContext(ctx).Raw(`SELECT count(customers.id) AS customers,
 count(*) FILTER (WHERE personal_until>now()) AS personal,
 count(*) FILTER (WHERE personal_until>now() AND personal_until<=now()+interval '7 days') AS expiring,
 (SELECT count(*) FROM customers WHERE `+pendingTrial+`) AS pending_trials,
 (SELECT count(*) FROM tags) AS tags,(SELECT count(*) FROM tag_readings) AS reads,
 (SELECT count(*) FROM subscription_orders WHERE `+openOrder+`) AS open_pix,
 (SELECT count(*) FROM subscription_orders WHERE `+openOrder+` AND reported_at IS NOT NULL) AS reported_pix,
 (SELECT coalesce(sum(amount_cents),0) FROM subscription_orders WHERE `+openOrder+` AND reported_at IS NOT NULL) AS reported_amount,
 p.revenue,p.payers,p.confirmed_pix,p.pix_revenue
 FROM customers RIGHT JOIN (
 SELECT coalesce(sum(p.amount_cents),0) AS revenue,count(DISTINCT p.customer_id) AS payers,
 count(o.payment_id) AS confirmed_pix,coalesce(sum(p.amount_cents) FILTER (WHERE o.payment_id IS NOT NULL),0) AS pix_revenue
 FROM manual_payments p LEFT JOIN subscription_orders o ON o.payment_id=p.id
 WHERE voided_at IS NULL AND paid_on>=?::date AND paid_on<?::date+interval '1 month'
 ) p ON customers.email<>? GROUP BY p.revenue,p.payers,p.confirmed_pix,p.pix_revenue`, month, month, s.AdminEmail).Scan(&m).Error
	m.Free = m.Customers - m.Personal
	return m, err
}

const PageSize = 25

func (s Store) Customers(ctx context.Context, q, filter string, offset int) ([]Customer, error) {
	where := map[string]string{
		"": "true", "gratuito": "(c.personal_until IS NULL OR c.personal_until<=now())",
		"pessoal":  "c.personal_until>now()",
		"vencendo": "c.personal_until>now() AND c.personal_until<=now()+interval '7 days'",
		"vencido":  "c.personal_until<=now()",
	}
	clause, ok := where[filter]
	if !ok || len(q) > 254 {
		return nil, ErrInvalid
	}
	var rows []Customer
	err := s.DB.WithContext(ctx).Raw("SELECT "+customerFields+" FROM customers c WHERE "+clause+`
 AND c.email<>? AND strpos(lower(c.email),lower(?))>0 ORDER BY expiring DESC,c.personal_until NULLS LAST,c.email LIMIT ? OFFSET ?`, s.AdminEmail, q, PageSize+1, offset).Scan(&rows).Error
	return rows, err
}

type CustomerReceipt struct {
	ID, Email               string
	Payments, Amount, Total int64
}

func (s Store) Receipts(ctx context.Context, start, end, search string, offset int) ([]CustomerReceipt, error) {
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
	var rows []CustomerReceipt
	err := s.DB.WithContext(ctx).Raw(`
 SELECT c.id,c.email,count(*) AS payments,sum(p.amount_cents) AS amount,
        sum(sum(p.amount_cents)) OVER ()::bigint AS total
 FROM manual_payments p JOIN customers c ON c.id=p.customer_id
 WHERE p.voided_at IS NULL AND strpos(lower(c.email),lower(?))>0
   AND p.paid_on BETWEEN coalesce(nullif(?,'')::date,'-infinity'::date)
                     AND coalesce(nullif(?,'')::date,'infinity'::date)
 GROUP BY c.id,c.email ORDER BY amount DESC,c.email,c.id LIMIT ? OFFSET ?`,
		search, start, end, PageSize+1, offset).Scan(&rows).Error
	return rows, err
}

const paymentFields = `SELECT p.id,p.customer_id,c.email,p.paid_on,p.amount_cents,p.method,p.reference,p.voided_at,
 a.email AS admin,v.email AS voided_by FROM manual_payments p
 JOIN customers c ON c.id=p.customer_id JOIN customers a ON a.id=p.admin_id LEFT JOIN customers v ON v.id=p.voided_by `

func (s Store) Payments(ctx context.Context, month string, offset int) ([]Payment, error) {
	var rows []Payment
	err := s.DB.WithContext(ctx).Raw(paymentFields+`WHERE p.paid_on>=?::date AND p.paid_on<?::date+interval '1 month'
 ORDER BY p.paid_on DESC,p.id DESC LIMIT ? OFFSET ?`, month, month, PageSize+1, offset).Scan(&rows).Error
	return rows, err
}

func (s Store) Details(ctx context.Context, id string) (Details, error) {
	db := s.DB.WithContext(ctx)
	var d Details
	if err := db.Raw("SELECT "+customerFields+" FROM customers c WHERE c.id=?", id).Scan(&d.Customer).Error; err != nil {
		return d, err
	}
	if d.ID == "" {
		return d, ErrMissing
	}
	if err := db.Raw(`SELECT t.public_id,t.model,t.paused,v.description,
 (SELECT count(*) FROM tag_readings r WHERE r.tag_id=t.id) AS reads
 FROM tags t LEFT JOIN tag_revisions v ON (v.tag_id,v.number)=(t.id,t.current_revision)
 WHERE t.customer_id=? ORDER BY t.issued_at DESC`, id).Scan(&d.Items).Error; err != nil {
		return d, err
	}
	if err := db.Raw(paymentFields+" WHERE p.customer_id=? ORDER BY p.paid_on DESC,p.id DESC LIMIT 25", id).Scan(&d.Payments).Error; err != nil {
		return d, err
	}
	err := db.Raw(`SELECT c.email AS admin,h.is_trial,h.changed_at,h.previous_until,h.new_until FROM plan_changes h
 JOIN customers c ON c.id=h.admin_id WHERE h.customer_id=? ORDER BY h.id DESC LIMIT 25`, id).Scan(&d.Changes).Error
	return d, err
}

func (s Store) SetPlan(ctx context.Context, actor, id, previous, date string, notify bool) error {
	var until *time.Time
	if date != "gratuito" {
		t, err := time.Parse("2006-01-02", date)
		if err != nil || !t.After(time.Now()) {
			return ErrInvalid
		}
		until = &t
	}
	return s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var c Customer
		if err := tx.Raw("SELECT id,personal_until AS until FROM customers WHERE id=? FOR UPDATE", id).Scan(&c).Error; err != nil {
			return err
		}
		if c.ID == "" {
			return ErrMissing
		}
		if previous != c.Version() || date == previous || until == nil && (c.Until == nil || !c.Until.After(time.Now())) {
			return ErrConflict
		}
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
	})
}

func (c Customer) Version() string {
	if c.Until == nil {
		return ""
	}
	return c.Until.UTC().Format("2006-01-02")
}

var amountPattern = regexp.MustCompile(`^[0-9]{1,7}([.,][0-9]{1,2})?$`)

func cents(raw string) (int64, error) {
	if !amountPattern.MatchString(raw) {
		return 0, ErrInvalid
	}
	reais, decimal, _ := strings.Cut(strings.ReplaceAll(raw, ",", "."), ".")
	n, err := strconv.ParseInt(reais+(decimal + "00")[:2], 10, 64)
	if err != nil || n <= 0 {
		return 0, ErrInvalid
	}
	return n, nil
}

func BRL(n int64) string {
	whole := strconv.FormatInt(n/100, 10)
	for i := len(whole) - 3; i > 0; i -= 3 {
		whole = whole[:i] + "." + whole[i:]
	}
	return fmt.Sprintf("R$ %s,%02d", whole, n%100)
}

func (s Store) Record(ctx context.Context, actor, id, amount, method, ref, date, today string) error {
	n, err := cents(strings.TrimSpace(amount))
	if err != nil {
		return err
	}
	_, err = s.record(ctx, actor, id, n, method, ref, date, today)
	return err
}

func (s Store) record(ctx context.Context, actor, id string, n int64, method, ref, date, today string) (int64, error) {
	ref = strings.TrimSpace(ref)
	if ref == "" || !utf8.ValidString(ref) || utf8.RuneCountInString(ref) > 100 || strings.ContainsAny(ref, "\x00\n\r") {
		return 0, ErrInvalid
	}
	switch method {
	case "Pix", "Transferência", "Dinheiro", "Outro":
	default:
		return 0, ErrInvalid
	}
	if _, err := time.Parse("2006-01-02", date); err != nil || date > today || date < "2000-01-01" {
		return 0, ErrInvalid
	}
	var payment int64
	res := s.DB.WithContext(ctx).Raw(`INSERT INTO manual_payments(customer_id,admin_id,amount_cents,method,reference,paid_on)
 SELECT id,?::uuid,?,?,?,?::date FROM customers WHERE id=? ON CONFLICT DO NOTHING RETURNING id`, actor, n, method, ref, date, id).Scan(&payment)
	if res.Error != nil {
		return 0, res.Error
	}
	if res.RowsAffected == 0 {
		return 0, ErrConflict
	}
	return payment, nil
}
func (s Store) Void(ctx context.Context, actor, id string, payment int64) error {
	res := s.DB.WithContext(ctx).Exec("UPDATE manual_payments SET voided_at=now(),voided_by=? WHERE id=? AND customer_id=? AND voided_at IS NULL", actor, payment, id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrMissing
	}
	return nil
}
