// Package repository defines persistence contracts for administrative use cases.
package repository

import (
	"context"
	"time"

	"github.com/w-brunette/ptag/src/internal/admin/api"
	"github.com/w-brunette/ptag/src/internal/admin/internal/domain"
)

type Reports interface {
	Overview(ctx context.Context, month string) (api.Metrics, error)
	Customers(ctx context.Context, q, filter string, offset int) ([]api.Customer, error)
	Details(ctx context.Context, id string) (api.Details, error)
	Receipts(ctx context.Context, start, end, search string, offset int) ([]api.CustomerReceipt, error)
	Payments(ctx context.Context, month string, offset int) ([]api.Payment, error)
}

type Trials interface {
	RequestTrial(ctx context.Context, id string) error
	PendingTrials(ctx context.Context, offset int) ([]api.TrialRequest, error)
	ApproveTrial(ctx context.Context, actor, id string) error
}

type Orders interface {
	Order(ctx context.Context, id string) (api.Order, error)
	Pending(ctx context.Context, status string, limit, offset int) ([]api.Order, error)
	CreateOrder(ctx context.Context, order api.Order) error
	UpdateOrder(ctx context.Context, id, txid, action string) error
}

type Billing interface {
	WithBilling(ctx context.Context, fn func(BillingTx) error) error
	InsertPayment(ctx context.Context, actor, id string, p domain.Payment) (int64, error)
	Void(ctx context.Context, actor, id string, payment int64) error
}

// BillingTx operations share the transaction and locks until the callback returns.
type BillingTx interface {
	LockOrder(id, txid string) (api.Order, error)
	LockCustomer(id string) (api.Customer, error)
	RenewalDate(id string, months int) (string, error)
	SavePlan(actor string, customer api.Customer, until *time.Time, notify bool) error
	InsertPayment(ctx context.Context, actor, id string, p domain.Payment) (int64, error)
	SettleOrder(txid string, payment int64) error
}

type PlanOperator interface {
	SetUntilByEmail(ctx context.Context, email string, until *time.Time) error
}
