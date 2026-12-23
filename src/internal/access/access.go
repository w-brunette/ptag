// Package access manages single-use links and private customer sessions.
package access

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"net/mail"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/w-brunette/ptag/src/internal/access/api"
	"github.com/w-brunette/ptag/src/internal/access/internal/repository"
	"github.com/w-brunette/ptag/src/tags"
)

var (
	ErrName         = api.ErrName
	ErrInvalid      = api.ErrInvalid
	ErrTooManyLinks = api.ErrTooManyLinks
)

type Delivery func(ctx context.Context, email, token string) error
type Service struct {
	adminEmail string
	links      repository.Links
	sessions   repository.Sessions
	deliver    Delivery
}

func (s Service) AdminEnabled() bool { return s.adminEmail != "" }

func token() string {
	var buf [32]byte
	rand.Read(buf[:])
	return hex.EncodeToString(buf[:])
}
func digest(s string) []byte { v := sha256.Sum256([]byte(s)); return v[:] }

func (s Service) Request(ctx context.Context, email, model string) error {
	email = strings.ToLower(strings.TrimSpace(email))
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email || len(email) > 254 {
		return ErrInvalid
	}
	if model != "" && !tags.ValidModel(model) {
		return ErrInvalid
	}
	if email == s.adminEmail {
		model = ""
	}
	code := token()
	if err := s.links.StoreLink(ctx, digest(code), email, model); err != nil {
		return err
	}
	return s.deliver(ctx, email, code)
}

func (s Service) LinkInfo(ctx context.Context, code string) (LinkInfo, error) {
	return s.links.LinkInfo(ctx, digest(code))
}

func normalizeName(name string) (string, error) {
	name = strings.Join(strings.Fields(name), " ")
	if !utf8.ValidString(name) || utf8.RuneCountInString(name) > 80 || strings.IndexFunc(name, unicode.IsLetter) < 0 || strings.IndexFunc(name, unicode.IsControl) >= 0 {
		return "", ErrName
	}
	return name, nil
}

// Only legacy accounts can fill an unassigned name here.
func (s Service) SetInitialName(ctx context.Context, id, name string) error {
	name, err := normalizeName(name)
	if err != nil {
		return err
	}
	return s.sessions.SetInitialName(ctx, id, name)
}

// Confirm consumes the link, issues at most one tag and starts a session atomically.
func (s Service) Confirm(ctx context.Context, code, name string) (string, string, error) {
	session := token()
	var publicID string
	err := s.links.WithLogin(ctx, func(tx repository.LoginTx) error {
		link, err := tx.Consume(digest(code))
		if err != nil {
			return err
		}
		owner, err := tx.FindOwner(link.Email)
		if err != nil {
			return err
		}
		if owner == "" {
			displayName, err := normalizeName(name)
			if err != nil {
				return err
			}
			owner, err = tx.CreateOwner(link.Email, displayName)
			if err != nil {
				return err
			}
		}
		if link.Model != "" && link.Email != s.adminEmail {
			publicID, err = tx.IssueQR(owner, link.Model, rand.Text())
			if err != nil {
				return err
			}
		}
		return tx.StartSession(owner, digest(session))
	})
	if err != nil {
		return "", "", err
	}
	return session, publicID, nil
}

func (s Service) Current(ctx context.Context, session string) (Customer, error) {
	return s.sessions.Current(ctx, digest(session))
}

func (s Service) Owner(ctx context.Context, session string) (string, error) {
	customer, err := s.Current(ctx, session)
	return customer.ActorID, err
}

func (s Service) Logout(ctx context.Context, session string) error {
	return s.sessions.Logout(ctx, digest(session))
}
