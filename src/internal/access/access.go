// Package access manages single-use links and private customer sessions.
package access

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/mail"
	"strings"

	"gorm.io/gorm"
)

var (
	ErrInvalid         = errors.New("invalid access")
	ErrUnknownCustomer = errors.New("customer not found")
	ErrNoTags          = errors.New("customer has no tags")
	ErrTooManyLinks    = errors.New("too many access links")
)

type Delivery func(ctx context.Context, email, token string) error
type Service struct {
	DB      *gorm.DB
	Deliver Delivery
}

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
	switch model {
	case "", "pet", "produto", "outro":
	default:
		return ErrInvalid
	}
	db := s.DB.WithContext(ctx)
	if model == "" {
		var hasTags bool
		customer := db.Raw(`SELECT EXISTS (SELECT 1 FROM tags WHERE customer_id = customers.id)
 FROM customers WHERE email = ?`, email).Scan(&hasTags)
		if customer.Error != nil {
			return customer.Error
		}
		if customer.RowsAffected == 0 {
			return ErrUnknownCustomer
		}
		if !hasTags {
			return ErrNoTags
		}
	}
	code := token()
	result := db.Exec(`INSERT INTO access_links(digest,email,model)
 SELECT ?,?,NULLIF(?, '') WHERE
 (SELECT count(*) FROM access_links WHERE email=? AND created_at>now()-interval '15 minutes')<5`,
		digest(code), email, model, email)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrTooManyLinks
	}
	return s.Deliver(ctx, email, code)
}

// Confirm consumes the link, issues at most one tag and starts a session atomically.
func (s Service) Confirm(ctx context.Context, code string) (session, publicID string, err error) {
	session = token()
	err = s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var link struct{ Email, Model string }
		res := tx.Raw(`UPDATE access_links SET used_at=now() WHERE digest=? AND used_at IS NULL AND expires_at>now() RETURNING email,model`, digest(code)).Scan(&link)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected != 1 {
			return ErrInvalid
		}
		var owner string
		if err := tx.Raw(`INSERT INTO customers(email) VALUES (?) ON CONFLICT(email) DO UPDATE SET email=excluded.email RETURNING id`, link.Email).Scan(&owner).Error; err != nil {
			return err
		}
		if link.Model != "" {
			if err := tx.Raw(`INSERT INTO tags(customer_id,model) VALUES (?,?) RETURNING public_id`, owner, link.Model).Scan(&publicID).Error; err != nil {
				return err
			}
		}
		return tx.Exec("INSERT INTO customer_sessions(customer_id,digest) VALUES (?,?)", owner, digest(session)).Error
	})
	return
}
func (s Service) Owner(ctx context.Context, session string) (string, error) {
	var id string
	err := s.DB.WithContext(ctx).Raw("SELECT customer_id FROM customer_sessions WHERE digest=? AND expires_at>now()", digest(session)).Scan(&id).Error
	if err == nil && id == "" {
		err = ErrInvalid
	}
	return id, err
}
func (s Service) Logout(ctx context.Context, session string) error {
	return s.DB.WithContext(ctx).Exec("DELETE FROM customer_sessions WHERE digest=?", digest(session)).Error
}
