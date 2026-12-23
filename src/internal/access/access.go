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
	"time"
	"unicode"
	"unicode/utf8"

	"gorm.io/gorm"
)

var (
	ErrName         = errors.New("invalid customer name")
	ErrInvalid      = errors.New("invalid access")
	ErrTooManyLinks = errors.New("too many access links")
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

// LinkInfo checks the emailed token without consuming it on GET.
type LinkInfo struct{ Existing, IssueTag bool }

func (s Service) LinkInfo(ctx context.Context, code string) (LinkInfo, error) {
	var info LinkInfo
	res := s.DB.WithContext(ctx).Raw(`SELECT c.id IS NOT NULL AS existing,l.model IS NOT NULL AS issue_tag
 FROM access_links l LEFT JOIN customers c ON c.email=l.email
 WHERE l.digest=? AND l.used_at IS NULL AND l.expires_at>now()`, digest(code)).Scan(&info)
	if res.Error != nil {
		return info, res.Error
	}
	if res.RowsAffected == 0 {
		return info, ErrInvalid
	}
	return info, nil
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
	return s.DB.WithContext(ctx).Exec("UPDATE customers SET display_name=? WHERE id=? AND display_name IS NULL", name, id).Error
}

// Confirm consumes the link, issues at most one tag and starts a session atomically.
func (s Service) Confirm(ctx context.Context, code, name string) (session, publicID string, err error) {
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
		if err := tx.Raw("SELECT id FROM customers WHERE email=?", link.Email).Scan(&owner).Error; err != nil {
			return err
		}
		if owner == "" {
			displayName, err := normalizeName(name)
			if err != nil {
				return err
			}
			if err := tx.Raw(`INSERT INTO customers(email,display_name) VALUES (?,?) ON CONFLICT(email) DO UPDATE SET email=excluded.email RETURNING id`, link.Email, displayName).Scan(&owner).Error; err != nil {
				return err
			}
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

type Customer struct {
	ID, DisplayName              string
	ProtectionActive             bool
	TrialAvailable, TrialPending bool
	TrialUntil                   *time.Time
}

func (s Service) Current(ctx context.Context, session string) (Customer, error) {
	var customer Customer
	err := s.DB.WithContext(ctx).Raw(`SELECT c.id,c.display_name,coalesce(c.personal_until>now(),false) AS protection_active,
 c.trial_requested_at IS NULL AND (c.personal_until IS NULL OR c.personal_until<=now()) AS trial_available,
 c.trial_requested_at IS NOT NULL AND c.trial_until IS NULL AND (c.personal_until IS NULL OR c.personal_until<=now()) AS trial_pending,
 CASE WHEN c.personal_until>now() AND c.personal_until=c.trial_until THEN c.trial_until END AS trial_until
 FROM customer_sessions s JOIN customers c ON c.id=s.customer_id WHERE s.digest=? AND s.expires_at>now()`, digest(session)).Scan(&customer).Error
	if err == nil && customer.ID == "" {
		err = ErrInvalid
	}
	return customer, err
}

func (s Service) Owner(ctx context.Context, session string) (string, error) {
	customer, err := s.Current(ctx, session)
	return customer.ID, err
}

func (s Service) Logout(ctx context.Context, session string) error {
	return s.DB.WithContext(ctx).Exec("DELETE FROM customer_sessions WHERE digest=?", digest(session)).Error
}
