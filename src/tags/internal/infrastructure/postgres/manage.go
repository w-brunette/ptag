package postgres

import (
	"context"
	"encoding/json"

	"github.com/w-brunette/ptag/src/tags/api"
	"github.com/w-brunette/ptag/src/tags/internal/domain"
	"github.com/w-brunette/ptag/src/tags/internal/repository"
	"gorm.io/gorm"
)

func (r Repository) CurrentPhoto(ctx context.Context, owner, id string) ([]byte, error) {
	var row struct{ Photo []byte }
	err := r.DB.WithContext(ctx).Raw(`SELECT coalesce(s.thumbnail,s.photo) AS photo FROM tags t
 JOIN tag_revisions v ON (v.tag_id,v.number)=(t.id,t.current_revision)
 JOIN tag_revisions s ON s.tag_id=v.tag_id AND s.number=coalesce(v.photo_source,v.number)
 WHERE t.customer_id=? AND t.public_id::text=?`, owner, id).Scan(&row).Error
	if err == nil && len(row.Photo) == 0 {
		return nil, api.ErrUnavailable
	}
	return row.Photo, err
}

func (r Repository) List(ctx context.Context, owner string) ([]repository.Item, error) {
	var items []repository.Item
	err := r.DB.WithContext(ctx).Raw(`SELECT t.public_id,t.model,t.paused,t.current_revision AS revision,v.description,(v.photo_source IS NOT NULL OR octet_length(v.photo)>0) AS has_photo,
 (t.loans_enabled AND c.personal_until>now()) AS loans_enabled,(t.paused OR t.current_revision IS NULL OR t.access_until IS NULL OR t.access_until<=now()) AS loan_unavailable,
 (t.lost AND c.personal_until>now()) AS lost_mode,
 l.borrower,l.destination,l.checked_out_at,l.due_on,
 greatest(0,(now() AT TIME ZONE 'America/Sao_Paulo')::date-l.due_on) AS days_late,
 l.due_on < (now() AT TIME ZONE 'America/Sao_Paulo')::date AS overdue
 FROM tags t JOIN customers c ON c.id=t.customer_id LEFT JOIN tag_revisions v ON (t.id,t.current_revision)=(v.tag_id,v.number)
 LEFT JOIN tag_loans l ON c.personal_until>now() AND l.tag_id=t.id AND l.returned_at IS NULL
 WHERE t.customer_id=? ORDER BY issued_at DESC`, owner).Scan(&items).Error
	return items, err
}

func (r Repository) owned(ctx context.Context, owner, id string, lock bool) (string, repository.Item, error) {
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
		return "", repository.Item{}, res.Error
	}
	if res.RowsAffected == 0 {
		return "", repository.Item{}, api.ErrUnavailable
	}
	return row.ID, repository.Item{PublicID: id, Model: row.Model, Revision: row.Revision, Paused: row.Paused, LoansEnabled: row.LoansEnabled}, nil
}

// The history and activity panels share the same UTC calendar and tie-breaker.
const monthlyReadingRank = `row_number() OVER (
 PARTITION BY r.tag_id,date_trunc('month',r.read_at,'UTC')
 ORDER BY r.read_at DESC,r.id DESC)`

func (r Repository) Details(ctx context.Context, owner, id string) (repository.Details, error) {
	key, item, err := r.owned(ctx, owner, id, false)
	d := repository.Details{Item: item}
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
	if err = r.DB.WithContext(ctx).Raw(`SELECT number,published_at,description FROM tag_revisions
 WHERE tag_id=? AND number<=? ORDER BY number DESC`, key, item.Revision).Scan(&d.Publications).Error; err != nil {
		return d, err
	}
	err = r.DB.WithContext(ctx).Raw(`SELECT read_at AS at,revision,reason FROM (
 SELECT r.id,r.read_at,r.revision,r.reason,`+monthlyReadingRank+` AS position
 FROM tag_readings r WHERE r.tag_id=? AND NOT r.contact_only
 ) history WHERE position<=? ORDER BY read_at DESC,id DESC LIMIT 100`, key, api.MonthlyReadings).Scan(&d.History).Error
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
		return domain.Revision{}, api.ErrUnavailable
	}
	return r.Revision(ctx, key, n)
}
func (r Repository) Save(ctx context.Context, owner, id string, edit repository.Edit) error {
	return r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := Repository{DB: tx}
		key, item, err := repo.owned(ctx, owner, id, true)
		if err != nil {
			return err
		}
		if item.Revision != edit.Base {
			return api.ErrConflict
		}
		next := edit.Profile
		maxFields := api.MaxFields
		if item.Revision > 0 {
			old, err := repo.Revision(ctx, key, item.Revision)
			if err != nil {
				return err
			}
			if edit.KeepPhoto {
				next.Photo = old.Photo
			}
			// Existing profiles can keep their fields without adding more above the limit.
			maxFields = max(maxFields, len(old.Fields))
			if next.Equal(old) {
				return nil
			}
		}
		if len(next.Fields) > maxFields {
			return api.ErrFieldLimit
		}
		fields, err := json.Marshal(next.Fields)
		if err != nil {
			return err
		}
		if next.Fields == nil {
			fields = []byte("[]")
		}
		n := item.Revision + 1
		var source *int
		if len(next.Photo) > 0 && item.Revision > 0 {
			var previous int
			if edit.KeepPhoto {
				if err := tx.Raw("SELECT coalesce(photo_source,number) FROM tag_revisions WHERE tag_id=? AND number=?", key, item.Revision).Scan(&previous).Error; err != nil {
					return err
				}
			} else if err := tx.Raw("SELECT number FROM tag_revisions WHERE tag_id=? AND photo=? LIMIT 1", key, next.Photo).Scan(&previous).Error; err != nil {
				return err
			}
			if previous > 0 {
				source = &previous
				next.Photo = nil
				edit.Thumbnail = nil
			}
		}
		if err := tx.Exec("INSERT INTO tag_revisions(tag_id,number,description,fields,photo,thumbnail,photo_source) VALUES(?,?,?,?,?,?,?)", key, n, next.Description, string(fields), next.Photo, edit.Thumbnail, source).Error; err != nil {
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
		return api.ErrUnavailable
	}
	return nil
}

func (r Repository) CreateQR(ctx context.Context, owner, model, key string) (string, error) {
	var id string
	err := r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var limit int
		if err := tx.Raw("SELECT CASE WHEN personal_until>now() AND plus THEN 100 WHEN personal_until>now() THEN 20 ELSE 3 END FROM customers WHERE id=? FOR NO KEY UPDATE", owner).Scan(&limit).Error; err != nil {
			return err
		}
		// An identical form submission remains valid even at the limit.
		if err := tx.Raw("SELECT public_id FROM tags WHERE id=? AND customer_id=? AND model=?", key, owner, model).Scan(&id).Error; err != nil || id != "" {
			return err
		}
		var count int
		if err := tx.Raw("SELECT count(*) FROM tags WHERE customer_id=?", owner).Scan(&count).Error; err != nil {
			return err
		}
		if count >= limit {
			return api.ErrTagLimit
		}
		if err := tx.Raw("INSERT INTO tags(id,customer_id,model) VALUES (?,?,?) ON CONFLICT(id) DO NOTHING RETURNING public_id", key, owner, model).Scan(&id).Error; err != nil {
			return err
		}
		if id == "" {
			return api.ErrUnavailable
		}
		return nil
	})
	return id, err
}
