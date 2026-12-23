// Package api defines the access contract consumed by HTTP handlers.
package api

import (
	"context"
	"errors"
	"time"
)

var (
	ErrName         = errors.New("invalid customer name")
	ErrInvalid      = errors.New("invalid access")
	ErrTooManyLinks = errors.New("too many access links")
)

type Service interface {
	AdminEnabled() bool
	Request(ctx context.Context, email, model string) error
	LinkInfo(ctx context.Context, code string) (LinkInfo, error)
	SetInitialName(ctx context.Context, id, name string) error
	Confirm(ctx context.Context, code, name string) (session, publicID string, err error)
	Current(ctx context.Context, session string) (Customer, error)
	Logout(ctx context.Context, session string) error
	StartImpersonation(ctx context.Context, session, target string) error
	EndImpersonation(ctx context.Context, session, target string) error
}

// LinkInfo checks the emailed token without consuming it on GET.
type LinkInfo struct{ Existing, IssueTag bool }

type Customer struct {
	ActorID, Email               string
	Admin                        bool
	ID, DisplayName              string
	ProtectionActive             bool
	TrialAvailable, TrialPending bool
	TrialUntil                   *time.Time
}

func (c Customer) Impersonating() bool { return c.Admin && c.ID != c.ActorID }
