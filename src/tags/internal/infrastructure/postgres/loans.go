package postgres

import (
	"context"

	"github.com/w-brunette/ptag/src/tags/api"
	"github.com/w-brunette/ptag/src/tags/internal/domain"
	"github.com/w-brunette/ptag/src/tags/internal/repository"
	"gorm.io/gorm"
)

func ledgerForOwner(db *gorm.DB, owner, id string, lock bool) (string, repository.Ledger, error) {
	var row struct {
		ID, Description    string
		Enabled, Available bool
	}
	if !api.ValidID(id) {
		return "", repository.Ledger{}, api.ErrUnavailable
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
		return "", repository.Ledger{}, err
	}
	if row.ID == "" {
		return "", repository.Ledger{}, api.ErrUnavailable
	}
	return row.ID, repository.Ledger{PublicID: id, Description: row.Description, Enabled: row.Enabled, Available: row.Available}, nil
}

func (r Repository) Ledger(ctx context.Context, owner, id string) (repository.Ledger, error) {
	db := r.DB.WithContext(ctx)
	key, l, err := ledgerForOwner(db, owner, id, false)
	if err != nil {
		return l, err
	}
	var records []repository.Loan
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

func (r Repository) ApplyMovement(ctx context.Context, actor, id string, v domain.Movement) error {
	return r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		key, a, err := ledgerForOwner(tx, actor, id, true)
		if err != nil {
			return err
		}
		state := domain.LoanState{Enabled: a.Enabled, Available: a.Available}
		// Fetch even when there is no prior loan. Use the transaction clock for due dates.
		if err = tx.Raw(`SELECT to_char(now() AT TIME ZONE 'America/Sao_Paulo','YYYY-MM-DD') AS today,
 coalesce(l.id,0) AS last_id, l.id IS NOT NULL AND l.returned_at IS NULL AS open
 FROM (SELECT 1) AS base LEFT JOIN
 (SELECT id,returned_at FROM tag_loans WHERE tag_id=? ORDER BY id DESC LIMIT 1) l ON true`, key).Row().Scan(&state.Today, &state.LastID, &state.Open); err != nil {
			return err
		}
		if err = state.Check(v); err != nil {
			return err
		}
		switch v.Action {
		case "ativar", "desativar":
			return tx.Exec("UPDATE tags SET loans_enabled=? WHERE id=?", v.Action == "ativar", key).Error
		case "devolver":
			return tx.Exec("UPDATE tag_loans SET returned_at=clock_timestamp(),returned_by=? WHERE id=?", actor, state.LastID).Error
		case "retirar":
			return tx.Exec(`INSERT INTO tag_loans(tag_id,checked_out_by,borrower,destination,due_on)
 VALUES (?::uuid,?::uuid,?,?,NULLIF(?,'')::date)`, key, actor, v.Borrower, v.Destination, v.DueOn).Error
		}
		return domain.ErrMovement
	})
}
