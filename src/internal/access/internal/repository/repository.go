// Package repository defines the storage operations used by access and notifications.
package repository

import (
	"context"
	"time"

	"github.com/w-brunette/ptag/src/internal/access/api"
)

type Links interface {
	StoreLink(ctx context.Context, key []byte, email, model string) error
	LinkInfo(ctx context.Context, key []byte) (api.LinkInfo, error)
	WithLogin(ctx context.Context, fn func(LoginTx) error) error
}

type Link struct{ Email, Model string }

// LoginTx binds tag issuance and the new session to the consumed link.
type LoginTx interface {
	Consume(key []byte) (Link, error)
	FindOwner(email string) (string, error)
	CreateOwner(email, displayName string) (string, error)
	IssueQR(owner, model, request string) (string, error)
	StartSession(owner string, key []byte) error
}

type Sessions interface {
	Current(ctx context.Context, key []byte) (api.Customer, error)
	SetInitialName(ctx context.Context, id, name string) error
	Logout(ctx context.Context, key []byte) error
	StartImpersonation(ctx context.Context, key []byte, target string) error
	EndImpersonation(ctx context.Context, key []byte, target string) error
}

type Notice struct {
	Plus                  bool
	ID                    int64
	Kind, Email, PublicID string
	IsTrial               bool
	Until                 *time.Time
}

type Notifications interface {
	ClaimTagNotice(ctx context.Context) (Notice, error)
	ClaimPlanNotice(ctx context.Context) (Notice, error)
	MarkTagDelivered(ctx context.Context, id int64) error
	MarkPlanDelivered(ctx context.Context, id int64) error
}
