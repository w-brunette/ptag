package postgres

import (
	"context"

	"github.com/w-brunette/ptag/src/internal/admin/api"
	"gorm.io/gorm"
)

const pendingTrial = `trial_requested_at IS NOT NULL AND trial_until IS NULL AND (personal_until IS NULL OR personal_until<=now())`

func (s Repository) RequestTrial(ctx context.Context, id string) error {
	result := s.db.WithContext(ctx).Exec(`UPDATE customers SET trial_requested_at=now()
 WHERE id=? AND trial_requested_at IS NULL AND (personal_until IS NULL OR personal_until<=now())`, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return api.ErrConflict
	}
	return nil
}

func (s Repository) PendingTrials(ctx context.Context, offset int) ([]api.TrialRequest, error) {
	var requests []api.TrialRequest
	err := s.db.WithContext(ctx).Raw(`SELECT id,email,trial_requested_at AS requested_at FROM customers
 WHERE `+pendingTrial+` ORDER BY trial_requested_at,id LIMIT ? OFFSET ?`, api.PageSize+1, offset).Scan(&requests).Error
	return requests, err
}

// Serialize with paid activations and keep the request after approval to prevent reuse.
func (s Repository) ApproveTrial(ctx context.Context, actor, id string) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var change int64
		err := tx.Raw(`WITH pending AS (
 SELECT id,personal_until FROM customers WHERE id=? AND `+pendingTrial+` FOR UPDATE
 ), activated AS (
 UPDATE customers c SET personal_until=now()+interval '168 hours', trial_until=now()+interval '168 hours'
 FROM pending p WHERE c.id=p.id RETURNING c.id,p.personal_until AS previous_until,c.personal_until
 )
 INSERT INTO plan_changes(customer_id,admin_id,previous_until,new_until,is_trial)
 SELECT id,?,previous_until,personal_until,true FROM activated RETURNING id`, id, actor).Scan(&change).Error
		if err != nil {
			return err
		}
		if change == 0 {
			return api.ErrConflict
		}
		return tx.Exec("INSERT INTO plan_notices(change_id,kind,next_attempt) VALUES(?,'activated',now())", change).Error
	})
}
