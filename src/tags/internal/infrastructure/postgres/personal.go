package postgres

import (
	"context"
	"time"

	"github.com/w-brunette/ptag/src/tags/api"
	"github.com/w-brunette/ptag/src/tags/internal/domain"
	"github.com/w-brunette/ptag/src/tags/internal/repository"
	"gorm.io/gorm"
)

func (r Repository) Plan(ctx context.Context, owner string) (repository.Plan, error) {
	var plan repository.Plan
	// Use the database clock for both access and the calendar countdown. A renewal
	// preserves the original activation date. Legacy grants may have no history.
	err := r.DB.WithContext(ctx).Raw(`SELECT plus, personal_until AS until,
   coalesce(personal_until>now(),false) AS active,
   greatest(0, (personal_until AT TIME ZONE 'America/Sao_Paulo')::date -
               (now() AT TIME ZONE 'America/Sao_Paulo')::date) AS days_left,
   CASE WHEN personal_until = (SELECT new_until FROM plan_changes WHERE customer_id=c.id ORDER BY id DESC LIMIT 1)
   THEN (SELECT changed_at FROM plan_changes WHERE customer_id=c.id
         AND new_until IS NOT NULL AND (previous_until IS NULL OR previous_until <= changed_at)
         ORDER BY id DESC LIMIT 1)
   END AS started_at
 FROM customers c WHERE id=?`, owner).Scan(&plan).Error
	return plan, err
}

func (r Repository) personalDetails(ctx context.Context, owner, key string, d *repository.Details) error {
	db := r.DB.WithContext(ctx)
	var err error
	d.Plan, err = r.Plan(ctx, owner)
	if err != nil {
		return err
	}
	// Keep saved settings and messages for renewal, but never load them for a free account.
	if !d.Plan.Active {
		return nil
	}
	if err = db.Raw("SELECT lost,notify_reads,allow_messages FROM tags WHERE id=?", key).Scan(&d.Options).Error; err != nil {
		return err
	}
	d.Quota, err = monthlyQuota(db, key)
	if err != nil {
		return err
	}
	return db.Raw(`SELECT r.revision,r.read_at,body,sent_at,latitude::text,longitude::text FROM tag_messages m JOIN tag_readings r ON r.id=m.reading_id
 WHERE r.tag_id=? ORDER BY sent_at DESC LIMIT 100`, key).Scan(&d.Messages).Error
}

func (r Repository) Configure(ctx context.Context, owner, id string, o repository.Options) error {
	res := r.DB.WithContext(ctx).Exec(`UPDATE tags t SET lost=?,notify_reads=?,allow_messages=?
 FROM customers c WHERE c.id=t.customer_id AND c.id=? AND t.public_id::text=? AND c.personal_until>now()`, o.Lost, o.NotifyReads, o.AllowMessages, owner, id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return api.ErrUnavailable
	}
	return nil
}

// Call while holding the tag row lock to coalesce bursts across instances.
func enqueue(tx *gorm.DB, key, kind string) error {
	return tx.Exec(`INSERT INTO tag_notifications(tag_id,kind)
 SELECT ?::uuid,? WHERE NOT EXISTS(SELECT 1 FROM tag_notifications
 WHERE tag_id=? AND kind=? AND created_at>now()-interval '5 minutes')`, key, kind, key, kind).Error
}

func (r Repository) Record(ctx context.Context, v repository.Reading) (repository.Receipt, error) {
	var out repository.Receipt
	err := r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Serialize the shared monthly quota across all tags of the owner.
		var account struct {
			ID   string
			Plus bool
		}
		if err := tx.Raw(`SELECT c.id,c.plus FROM customers c JOIN tags t ON t.customer_id=c.id
 WHERE t.id=? AND c.personal_until>now() FOR NO KEY UPDATE OF c`, v.TagID).Scan(&account).Error; err != nil || account.ID == "" {
			return err
		}
		owner := account.ID
		limit := api.AccountMonthlyReadings
		if account.Plus {
			limit = api.PlusMonthlyReadings
		}
		at := v.At.UTC()
		start := time.Date(at.Year(), at.Month(), 1, 0, 0, 0, 0, time.UTC)
		var full bool
		if err := tx.Raw(`SELECT count(*)>=? FROM tags t JOIN tag_readings r ON r.tag_id=t.id
 WHERE t.customer_id=? AND NOT r.contact_only
 AND r.read_at>=? AND r.read_at<?`, limit, owner, start, start.AddDate(0, 1, 0)).Scan(&full).Error; err != nil {
			return err
		}
		var id string
		insert := func() error {
			return tx.Raw(`INSERT INTO tag_readings(tag_id,revision,reason,read_at,contact_only)
 VALUES (?,NULLIF(?,0),NULLIF(?, ''),?,?) RETURNING id`, v.TagID, v.Revision, v.Reason, v.At, full).Scan(&id).Error
		}
		if !full {
			if err := insert(); err != nil {
				return err
			}
		}
		if v.Reason != "" {
			return nil
		}
		var o repository.Options
		if err := tx.Raw(`SELECT lost,allow_messages,notify_reads FROM tags t JOIN customers c ON t.customer_id=c.id
 WHERE t.id=? AND c.personal_until>now() AND NOT t.paused AND t.access_until>now()
 AND t.current_revision=? FOR NO KEY UPDATE OF t`, v.TagID, v.Revision).Scan(&o).Error; err != nil {
			return err
		}
		out.Lost = o.Lost
		if o.Lost || o.AllowMessages {
			quota, err := monthlyQuota(tx, v.TagID)
			if err != nil {
				return err
			}
			if quota.Remaining > 0 {
				if full {
					// Discard expired receipts, retaining those linked to messages.
					if err := tx.Exec(`DELETE FROM tag_readings r WHERE r.tag_id=? AND r.contact_only
 AND r.read_at<=now()-interval '30 minutes'
 AND NOT EXISTS(SELECT 1 FROM tag_messages m WHERE m.reading_id=r.id)`, v.TagID).Error; err != nil {
						return err
					}
					if err := insert(); err != nil {
						return err
					}
				}
				out.ReadingID = id
			}
		}
		if o.Lost || o.NotifyReads {
			return enqueue(tx, v.TagID, "read")
		}
		return nil
	})
	return out, err
}

func monthlyQuota(db *gorm.DB, key string) (repository.Quota, error) {
	var q repository.Quota
	err := db.Raw(`SELECT greatest(0,? - count(*)) AS remaining,
 (date_trunc('month',now() AT TIME ZONE 'UTC') + interval '1 month') AT TIME ZONE 'UTC' AS renews
 FROM tag_messages m JOIN tag_readings r ON r.id=m.reading_id
 WHERE r.tag_id=? AND m.sent_at>=date_trunc('month',now(),'UTC')`, domain.MonthlyMessages, key).Scan(&q).Error
	return q, err
}

func (r Repository) SaveMessage(ctx context.Context, publicID, reading, body string, lat, lon *float64) error {
	return r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var key string
		res := tx.Raw(`SELECT t.id FROM tags t JOIN customers c ON c.id=t.customer_id
 JOIN tag_readings r ON t.id=r.tag_id AND r.revision IS NOT NULL
 WHERE t.public_id=? AND r.id=? AND r.read_at>now()-interval '30 minutes'
 AND NOT t.paused AND t.access_until>now() AND c.personal_until>now()
 AND (t.lost OR t.allow_messages) FOR NO KEY UPDATE OF t`, publicID, reading).Scan(&key)
		if res.Error != nil {
			return res.Error
		}
		if key == "" {
			return api.ErrUnavailable
		}
		// The tag lock serializes quota checks even for distinct readings.
		quota, err := monthlyQuota(tx, key)
		if err != nil {
			return err
		}
		if quota.Remaining == 0 {
			return api.ErrUnavailable
		}
		res = tx.Exec(`INSERT INTO tag_messages(reading_id,body,latitude,longitude) VALUES(?,?,?,?) ON CONFLICT DO NOTHING`, reading, body, lat, lon)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return api.ErrConflict
		}
		return enqueue(tx, key, "message")
	})
}

func (r Repository) Inbox(ctx context.Context, owner string, offset, limit int) ([]repository.Message, error) {
	var messages []repository.Message
	err := r.DB.WithContext(ctx).Raw(`SELECT t.public_id,t.model,v.description,r.revision,r.read_at,
 m.body,m.sent_at,m.latitude::text,m.longitude::text
 FROM tags t JOIN customers c ON c.id=t.customer_id
 JOIN tag_readings r ON r.tag_id=t.id JOIN tag_messages m ON m.reading_id=r.id
 JOIN tag_revisions v ON (v.tag_id,v.number)=(r.tag_id,r.revision)
 WHERE t.customer_id=? AND c.personal_until>now()
 ORDER BY m.sent_at DESC,m.reading_id DESC LIMIT ? OFFSET ?`, owner, limit, offset).Scan(&messages).Error
	return messages, err
}
