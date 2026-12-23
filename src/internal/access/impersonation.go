package access

import (
	"context"

	"gorm.io/gorm"
)

// Keep the authenticated session bound to the operator. Only the effective
// customer changes, and only for this session.
func (s Service) StartImpersonation(ctx context.Context, session, target string) error {
	return s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		key := digest(session)
		if err := tx.Exec(`UPDATE admin_impersonations SET session_digest=NULL
 WHERE session_digest=? AND expires_at<=now()`, key).Error; err != nil {
			return err
		}
		res := tx.Exec(`INSERT INTO admin_impersonations(session_digest,admin_id,customer_id,expires_at)
 SELECT s.digest,a.id,c.id,least(s.expires_at,now()+interval '30 minutes')
 FROM customer_sessions s JOIN customers a ON a.id=s.customer_id
 JOIN customers c ON c.id=? AND c.id<>a.id
 WHERE s.digest=? AND s.expires_at>now() AND a.email=? AND a.email<>''
 ON CONFLICT (session_digest) DO NOTHING`, target, key, s.AdminEmail)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected != 1 {
			return ErrInvalid
		}
		return nil
	})
}

func (s Service) EndImpersonation(ctx context.Context, session, target string) error {
	res := s.DB.WithContext(ctx).Exec(`UPDATE admin_impersonations i SET session_digest=NULL,ended_at=now()
 FROM customer_sessions s JOIN customers a ON a.id=s.customer_id
 WHERE i.session_digest=s.digest AND i.admin_id=a.id AND i.customer_id=? AND s.digest=?
 AND a.email=? AND a.email<>'' AND s.expires_at>now() AND i.expires_at>now()`, target, digest(session), s.AdminEmail)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected != 1 {
		return ErrInvalid
	}
	return nil
}
