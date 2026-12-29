package postgres

import (
	"context"

	"github.com/w-brunette/ptag/src/internal/access/internal/repository"
)

func (s Repository) ClaimTagNotice(ctx context.Context) (repository.Notice, error) {
	var notice repository.Notice
	db := s.db.WithContext(ctx)
	err := db.Raw(`WITH candidate AS (
 SELECT n.id,c.email,t.public_id FROM tag_notifications n
 JOIN tags t ON n.tag_id=t.id JOIN customers c ON c.id=t.customer_id
 WHERE n.delivered_at IS NULL AND n.attempts<5 AND n.next_attempt<=now()
 AND n.created_at>now()-interval '24 hours' AND c.personal_until>now()
 AND NOT t.paused AND t.access_until>now() AND
 (t.lost OR (n.kind='read' AND t.notify_reads) OR (n.kind='message' AND t.allow_messages))
 ORDER BY n.next_attempt,n.id LIMIT 1 FOR UPDATE OF n SKIP LOCKED
 ) UPDATE tag_notifications n SET attempts=attempts+1,
 next_attempt=now()+interval '1 minute'*(attempts+1)
 FROM candidate WHERE candidate.id=n.id RETURNING n.id,n.kind,candidate.email,candidate.public_id`).Scan(&notice).Error
	return notice, err
}

func (s Repository) MarkTagDelivered(ctx context.Context, id int64) error {
	return s.db.WithContext(ctx).Exec("UPDATE tag_notifications SET delivered_at=now() WHERE id=?", id).Error
}

func (s Repository) ClaimPlanNotice(ctx context.Context) (repository.Notice, error) {
	var notice repository.Notice
	db := s.db.WithContext(ctx)
	err := db.Raw(`WITH candidate AS (
 SELECT n.id,c.email,h.new_until,h.plus,h.is_trial FROM plan_notices n
 JOIN plan_changes h ON h.id=n.change_id
 JOIN customers c ON c.id=h.customer_id
 WHERE n.delivered_at IS NULL AND n.attempts<5 AND n.next_attempt<=now()
 AND c.personal_until IS NOT DISTINCT FROM h.new_until
 AND (h.new_until IS NULL OR h.new_until>now())
 AND NOT EXISTS(SELECT 1 FROM plan_changes later WHERE later.customer_id=h.customer_id AND later.id>h.id)
 ORDER BY n.next_attempt,n.id LIMIT 1 FOR UPDATE OF n SKIP LOCKED
 ) UPDATE plan_notices n SET attempts=attempts+1,next_attempt=now()+interval '1 minute'*(attempts+1)
 FROM candidate WHERE candidate.id=n.id RETURNING n.id,n.kind,candidate.email,candidate.plus,candidate.is_trial,candidate.new_until AS until`).Scan(&notice).Error
	return notice, err
}

func (s Repository) MarkPlanDelivered(ctx context.Context, id int64) error {
	return s.db.WithContext(ctx).Exec("UPDATE plan_notices SET delivered_at=now() WHERE id=?", id).Error
}
