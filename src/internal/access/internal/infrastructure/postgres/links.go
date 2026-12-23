package postgres

import (
	"context"

	"github.com/w-brunette/ptag/src/internal/access/api"
	"github.com/w-brunette/ptag/src/internal/access/internal/repository"
	"github.com/w-brunette/ptag/src/tags"
	"gorm.io/gorm"
)

type Repository struct {
	db         *gorm.DB
	adminEmail string
}

func New(db *gorm.DB, adminEmail string) Repository {
	return Repository{db: db, adminEmail: adminEmail}
}

func (s Repository) StoreLink(ctx context.Context, key []byte, email, model string) error {
	db := s.db.WithContext(ctx)
	result := db.Exec(`INSERT INTO access_links(digest,email,model)
 SELECT ?,?,NULLIF(?, '') WHERE
 (SELECT count(*) FROM access_links WHERE email=? AND created_at>now()-interval '15 minutes')<5`,
		key, email, model, email)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return api.ErrTooManyLinks
	}
	return nil
}

func (s Repository) LinkInfo(ctx context.Context, key []byte) (api.LinkInfo, error) {
	var info api.LinkInfo
	res := s.db.WithContext(ctx).Raw(`SELECT c.id IS NOT NULL AS existing,l.model IS NOT NULL AS issue_tag
 FROM access_links l LEFT JOIN customers c ON c.email=l.email
 WHERE l.digest=? AND l.used_at IS NULL AND l.expires_at>now()`, key).Scan(&info)
	if res.Error != nil {
		return info, res.Error
	}
	if res.RowsAffected == 0 {
		return info, api.ErrInvalid
	}
	return info, nil
}

type loginTx struct {
	db  *gorm.DB
	ctx context.Context
}

func (s Repository) WithLogin(ctx context.Context, fn func(repository.LoginTx) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error { return fn(loginTx{db: tx, ctx: ctx}) })
}

func (t loginTx) Consume(key []byte) (repository.Link, error) {
	var link repository.Link
	res := t.db.Raw(`UPDATE access_links SET used_at=now() WHERE digest=? AND used_at IS NULL AND expires_at>now() RETURNING email,model`, key).Scan(&link)
	if res.Error != nil {
		return link, res.Error
	}
	if res.RowsAffected != 1 {
		return link, api.ErrInvalid
	}
	return link, nil
}

func (t loginTx) FindOwner(email string) (string, error) {
	var owner string
	err := t.db.Raw("SELECT id FROM customers WHERE email=?", email).Scan(&owner).Error
	return owner, err
}

func (t loginTx) CreateOwner(email, displayName string) (string, error) {
	var owner string
	err := t.db.Raw(`INSERT INTO customers(email,display_name) VALUES (?,?) ON CONFLICT(email) DO UPDATE SET email=excluded.email RETURNING id`, email, displayName).Scan(&owner).Error
	return owner, err
}

func (t loginTx) IssueQR(owner, model, request string) (string, error) {
	return tags.New(t.db).IssueQR(t.ctx, owner, model, request)
}

func (t loginTx) StartSession(owner string, key []byte) error {
	return t.db.Exec("INSERT INTO customer_sessions(customer_id,digest) VALUES (?,?)", owner, key).Error
}
