package postgres

import (
	"context"
	"encoding/json"
	"github.com/w-brunette/ptag/src/tags/internal/application"
	"github.com/w-brunette/ptag/src/tags/internal/domain"
	"gorm.io/gorm"
)

func (r Repository) List(ctx context.Context, owner string) ([]application.Item, error) {
	var items []application.Item
	err := r.DB.WithContext(ctx).Raw(`SELECT t.public_id,t.model,t.paused,t.current_revision AS revision,v.description,
 (t.loans_enabled AND c.personal_until>now()) AS loans_enabled,(t.paused OR t.current_revision IS NULL OR t.access_until IS NULL OR t.access_until<=now()) AS loan_unavailable,
 l.borrower,l.due_on < (now() AT TIME ZONE 'America/Sao_Paulo')::date AS overdue
 FROM tags t JOIN customers c ON c.id=t.customer_id LEFT JOIN tag_revisions v ON (t.id,t.current_revision)=(v.tag_id,v.number)
 LEFT JOIN tag_loans l ON c.personal_until>now() AND l.tag_id=t.id AND l.returned_at IS NULL
 WHERE t.customer_id=? ORDER BY issued_at DESC`, owner).Scan(&items).Error
	return items, err
}

func (r Repository) owned(ctx context.Context, owner, id string, lock bool) (string, application.Item, error) {
	var row struct {
		ID, Model    string
		Revision     int
		Paused       bool
		LoansEnabled bool
	}
	query := "SELECT id,model,loans_enabled,current_revision AS revision,paused FROM tags WHERE customer_id=? AND public_id::text=?"
	if lock {
		query += " FOR UPDATE"
	}
	res := r.DB.WithContext(ctx).Raw(query, owner, id).Scan(&row)
	if res.Error != nil {
		return "", application.Item{}, res.Error
	}
	if res.RowsAffected == 0 {
		return "", application.Item{}, application.ErrUnavailable
	}
	return row.ID, application.Item{PublicID: id, Model: row.Model, Revision: row.Revision, Paused: row.Paused, LoansEnabled: row.LoansEnabled}, nil
}

// The history and activity panels share the same UTC calendar and tie-breaker.
const monthlyReadingRank = `row_number() OVER (
 PARTITION BY r.tag_id,date_trunc('month',r.read_at,'UTC')
 ORDER BY r.read_at DESC,r.id DESC)`

func (r Repository) Details(ctx context.Context, owner, id string) (application.Details, error) {
	key, item, err := r.owned(ctx, owner, id, false)
	d := application.Details{Item: item}
	if err != nil {
		return d, err
	}
	if item.Revision > 0 {
		d.Current, err = r.Revision(ctx, key, item.Revision)
		if err != nil {
			return d, err
		}
	}
	if err = r.personalDetails(ctx, owner, key, &d); err != nil || !d.Plan.Active {
		d.LoansEnabled = false
		return d, err
	}
	err = r.DB.WithContext(ctx).Raw(`SELECT read_at AS at,revision,reason FROM (
 SELECT r.id,r.read_at,r.revision,r.reason,`+monthlyReadingRank+` AS position
 FROM tag_readings r WHERE r.tag_id=?
 ) history WHERE position<=? ORDER BY read_at DESC,id DESC LIMIT 100`, key, application.MonthlyReadings).Scan(&d.History).Error
	return d, err
}
func (r Repository) Snapshot(ctx context.Context, owner, id string, n int) (domain.Revision, error) {
	key, item, err := r.owned(ctx, owner, id, false)
	if err != nil {
		return domain.Revision{}, err
	}
	plan, err := r.Plan(ctx, owner)
	if err != nil {
		return domain.Revision{}, err
	}
	if !plan.Active || n < 1 || n > item.Revision {
		return domain.Revision{}, application.ErrUnavailable
	}
	return r.Revision(ctx, key, n)
}
func (r Repository) Save(ctx context.Context, owner, id string, edit application.Edit) error {
	return r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := Repository{DB: tx}
		key, item, err := repo.owned(ctx, owner, id, true)
		if err != nil {
			return err
		}
		if item.Revision != edit.Base {
			return application.ErrConflict
		}
		next := edit.Profile
		if item.Revision > 0 {
			old, err := repo.Revision(ctx, key, item.Revision)
			if err != nil {
				return err
			}
			if edit.KeepPhoto {
				next.Photo = old.Photo
			}
			if next.Equal(old) {
				return nil
			}
		}
		fields, err := json.Marshal(next.Fields)
		if err != nil {
			return err
		}
		if next.Fields == nil {
			fields = []byte("[]")
		}
		n := item.Revision + 1
		if err := tx.Exec("INSERT INTO tag_revisions(tag_id,number,description,fields,photo) VALUES(?,?,?,?,?)", key, n, next.Description, string(fields), next.Photo).Error; err != nil {
			return err
		}
		// During the QR pilot, access has no billing deadline.
		return tx.Exec("UPDATE tags SET current_revision=?,access_until=COALESCE(access_until,DATE '9999-12-31') WHERE id=?", n, key).Error
	})
}
func (r Repository) Pause(ctx context.Context, owner, id string, paused bool) error {
	res := r.DB.WithContext(ctx).Exec("UPDATE tags SET paused=? WHERE customer_id=? AND public_id::text=?", paused, owner, id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return application.ErrUnavailable
	}
	return nil
}

func (r Repository) CreateQR(ctx context.Context, owner, model, key string) (string, error) {
	db := r.DB.WithContext(ctx)
	err := db.Exec("INSERT INTO tags(id,customer_id,model) VALUES (?,?,?) ON CONFLICT(id) DO NOTHING", key, owner, model).Error
	if err != nil {
		return "", err
	}
	var id string
	result := db.Raw("SELECT public_id FROM tags WHERE id=? AND customer_id=? AND model=?", key, owner, model).Scan(&id)
	if result.Error != nil {
		return "", result.Error
	}
	if id == "" {
		return "", application.ErrUnavailable
	}
	return id, nil
}
