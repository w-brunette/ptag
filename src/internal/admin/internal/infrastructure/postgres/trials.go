package postgres

import (
	"context"

	"github.com/w-brunette/ptag/src/internal/admin/api"
	"gorm.io/gorm"
)

const convertedTrial = `EXISTS (
 SELECT 1 FROM subscription_orders o JOIN manual_payments p ON p.id=o.payment_id
 WHERE o.customer_id=h.customer_id AND p.voided_at IS NULL AND p.recorded_at>=h.changed_at)`

func (s Repository) ListTrials(ctx context.Context, offset int) ([]api.Trial, error) {
	var rows []api.Trial
	err := s.db.WithContext(ctx).Raw(`SELECT c.id,c.email,h.changed_at AS activated_at,`+convertedTrial+` AS converted
 FROM plan_changes h JOIN customers c ON c.id=h.customer_id WHERE h.is_trial
 ORDER BY h.changed_at DESC,h.id DESC LIMIT ? OFFSET ?`, api.PageSize+1, offset).Scan(&rows).Error
	return rows, err
}

// Lock against concurrent renewals and record the customer as the actor.
func (s Repository) ActivateTrial(ctx context.Context, id string) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var change int64
		err := tx.Raw(`WITH eligible AS (
 SELECT id,personal_until FROM customers WHERE id=? AND trial_until IS NULL AND (personal_until IS NULL OR personal_until<=now()) FOR UPDATE
 ), activated AS (
 UPDATE customers c SET plus=false,trial_requested_at=now(), personal_until=now()+interval '168 hours', trial_until=now()+interval '168 hours'
 FROM eligible p WHERE c.id=p.id RETURNING c.id,p.personal_until AS previous_until,c.personal_until
 )
 INSERT INTO plan_changes(customer_id,admin_id,previous_until,new_until,is_trial)
 SELECT id,id,previous_until,personal_until,true FROM activated RETURNING id`, id).Scan(&change).Error
		if err != nil {
			return err
		}
		if change == 0 {
			return api.ErrConflict
		}
		return tx.Exec("INSERT INTO plan_notices(change_id,kind,next_attempt) VALUES(?,'activated',now())", change).Error
	})
}
