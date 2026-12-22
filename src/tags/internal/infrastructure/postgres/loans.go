package postgres

import (
	"context"

	"github.com/w-brunette/ptag/src/tags/internal/application"
	"github.com/w-brunette/ptag/src/tags/internal/domain"
	"gorm.io/gorm"
)

func ledgerForOwner(db *gorm.DB, owner, id string, lock bool) (string, application.Ledger, error) {
	var row struct {
		ID, Description    string
		Enabled, Available bool
	}
	if !application.UUID.MatchString(id) {
		return "", application.Ledger{}, application.ErrUnavailable
	}
	query := `SELECT t.id,t.loans_enabled AS enabled,
 (NOT t.paused AND t.current_revision IS NOT NULL AND t.access_until>now()) AS available,v.description
 FROM tags t JOIN customers c ON c.id=t.customer_id AND c.personal_until>now()
 LEFT JOIN tag_revisions v ON (t.id,t.current_revision)=(v.tag_id,v.number)
 WHERE t.public_id=? AND t.customer_id=? AND t.model IN ('produto','outro')`
	if lock {
		query += " FOR UPDATE OF t"
	}
	if err := db.Raw(query, id, owner).Scan(&row).Error; err != nil {
		return "", application.Ledger{}, err
	}
	if row.ID == "" {
		return "", application.Ledger{}, application.ErrUnavailable
	}
	return row.ID, application.Ledger{PublicID: id, Description: row.Description, Enabled: row.Enabled, Available: row.Available}, nil
}

func (r Repository) Ledger(ctx context.Context, owner, id string) (application.Ledger, error) {
	db := r.DB.WithContext(ctx)
	key, l, err := ledgerForOwner(db, owner, id, false)
	if err != nil {
		return l, err
	}
	var records []application.Loan
	err = db.Raw(`SELECT id,borrower,destination,due_on,checked_out_at,returned_at,
 due_on < (now() AT TIME ZONE 'America/Sao_Paulo')::date AS overdue
 FROM tag_loans WHERE tag_id=? ORDER BY id DESC LIMIT 100`, key).Scan(&records).Error
	if err != nil {
		return l, err
	}
	if len(records) > 0 {
		l.LastID = records[0].ID
		if records[0].ReturnedAt == nil {
			l.Current = &records[0]
			records = records[1:]
		}
		l.History = records
	}
	return l, nil
}

func (r Repository) ApplyMovement(ctx context.Context, actor, id string, v application.Movement) error {
	return r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		key, a, err := ledgerForOwner(tx, actor, id, true)
		if err != nil {
			return err
		}
		if v.Action == "ativar" {
			return tx.Exec("UPDATE tags SET loans_enabled=true WHERE id=?", key).Error
		}
		if !a.Enabled {
			return application.ErrUnavailable
		}
		// Check the last movement after taking the tag lock, so stale forms cannot
		// return someone else's loan or repeat a checkout after a return.
		var last struct {
			ID   int64
			Open bool
		}
		if err = tx.Raw(`SELECT id,returned_at IS NULL AS open
 FROM tag_loans WHERE tag_id=? ORDER BY id DESC LIMIT 1`, key).Scan(&last).Error; err != nil {
			return err
		}
		switch v.Action {
		case "desativar":
			if last.Open {
				return application.ErrConflict
			}
			return tx.Exec("UPDATE tags SET loans_enabled=false WHERE id=?", key).Error
		case "devolver":
			if !last.Open || last.ID != v.LastID {
				return application.ErrConflict
			}
			return tx.Exec("UPDATE tag_loans SET returned_at=clock_timestamp(),returned_by=? WHERE id=?", actor, last.ID).Error
		case "retirar":
			if !a.Available || last.Open || last.ID != v.LastID {
				return application.ErrConflict
			}
			result := tx.Exec(`INSERT INTO tag_loans(tag_id,checked_out_by,borrower,destination,due_on)
 SELECT ?::uuid,?::uuid,?,?,NULLIF(?,'')::date
 WHERE NULLIF(?,'') IS NULL OR NULLIF(?,'')::date >= (now() AT TIME ZONE 'America/Sao_Paulo')::date`,
				key, actor, v.Borrower, v.Destination, v.DueOn, v.DueOn, v.DueOn)
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected == 0 {
				return domain.ErrInvalid
			}
			return nil
		}
		return domain.ErrInvalid
	})
}
