package postgres

import (
	"context"

	"github.com/w-brunette/ptag/src/internal/access/api"
	"gorm.io/gorm"
)

func (s Repository) SetInitialName(ctx context.Context, id, name string) error {
	return s.db.WithContext(ctx).Exec("UPDATE customers SET display_name=? WHERE id=? AND display_name IS NULL", name, id).Error
}

func (s Repository) Current(ctx context.Context, key []byte) (api.Customer, error) {
	var customer api.Customer
	err := s.db.WithContext(ctx).Raw(`SELECT a.id AS actor_id,a.email=? AND a.email<>'' AS admin,
 c.id,c.email,c.display_name,coalesce(c.personal_until>now(),false) AS protection_active,
 c.trial_requested_at IS NULL AND (c.personal_until IS NULL OR c.personal_until<=now()) AS trial_available,
 c.trial_requested_at IS NOT NULL AND c.trial_until IS NULL AND (c.personal_until IS NULL OR c.personal_until<=now()) AS trial_pending,
 CASE WHEN c.personal_until>now() AND c.personal_until=c.trial_until THEN c.trial_until END AS trial_until
 FROM customer_sessions s JOIN customers a ON a.id=s.customer_id
 LEFT JOIN admin_impersonations i ON i.session_digest=s.digest AND i.admin_id=a.id
 AND i.expires_at>now() AND i.ended_at IS NULL AND a.email=? AND a.email<>''
 JOIN customers c ON c.id=coalesce(i.customer_id,a.id)
 WHERE s.digest=? AND s.expires_at>now()`, s.adminEmail, s.adminEmail, key).Scan(&customer).Error
	if err == nil && customer.ID == "" {
		err = api.ErrInvalid
	}
	return customer, err
}

func (s Repository) Logout(ctx context.Context, key []byte) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("UPDATE admin_impersonations SET session_digest=NULL,ended_at=least(now(),expires_at) WHERE session_digest=?", key).Error; err != nil {
			return err
		}
		return tx.Exec("DELETE FROM customer_sessions WHERE digest=?", key).Error
	})
}

// Keep the authenticated session bound to the operator. Only the effective
// customer changes, and only for this session.
func (s Repository) StartImpersonation(ctx context.Context, key []byte, target string) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(`UPDATE admin_impersonations SET session_digest=NULL
 WHERE session_digest=? AND expires_at<=now()`, key).Error; err != nil {
			return err
		}
		res := tx.Exec(`INSERT INTO admin_impersonations(session_digest,admin_id,customer_id,expires_at)
 SELECT s.digest,a.id,c.id,least(s.expires_at,now()+interval '30 minutes')
 FROM customer_sessions s JOIN customers a ON a.id=s.customer_id
 JOIN customers c ON c.id=? AND c.id<>a.id
 WHERE s.digest=? AND s.expires_at>now() AND a.email=? AND a.email<>''
 ON CONFLICT (session_digest) DO NOTHING`, target, key, s.adminEmail)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected != 1 {
			return api.ErrInvalid
		}
		return nil
	})
}

func (s Repository) EndImpersonation(ctx context.Context, key []byte, target string) error {
	res := s.db.WithContext(ctx).Exec(`UPDATE admin_impersonations i SET session_digest=NULL,ended_at=now()
 FROM customer_sessions s JOIN customers a ON a.id=s.customer_id
 WHERE i.session_digest=s.digest AND i.admin_id=a.id AND i.customer_id=? AND s.digest=?
 AND a.email=? AND a.email<>'' AND s.expires_at>now() AND i.expires_at>now()`, target, key, s.adminEmail)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected != 1 {
		return api.ErrInvalid
	}
	return nil
}
