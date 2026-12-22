package access

import (
	"context"
	"log/slog"
	"time"

	"gorm.io/gorm"
)

type Alerts struct {
	DB     *gorm.DB
	Origin string
	Send   SendMail
}

func (a Alerts) Run(ctx context.Context) {
	timer := time.NewTimer(0)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			planned, planErr := a.NextPlanNotice(ctx)
			if planErr != nil {
				slog.Error("Falha ao processar aviso de assinatura")
			}
			sent, err := a.Next(ctx)
			switch {
			case err != nil:
				slog.Error("Falha ao processar aviso PTAG")
				timer.Reset(30 * time.Second)
			case sent || planned:
				timer.Reset(100 * time.Millisecond)
			default:
				timer.Reset(5 * time.Second)
			}
		}
	}
}

// Next leases a single alert. The network call does not hold a database lock.
func (a Alerts) Next(ctx context.Context) (bool, error) {
	var notice struct {
		ID                    int64
		Kind, Email, PublicID string
	}
	db := a.DB.WithContext(ctx)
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
	if err != nil || notice.ID == 0 {
		return false, err
	}
	subject, section := "Sua tag foi consultada", "#historico"
	if notice.Kind == "message" {
		subject, section = "Você recebeu uma mensagem privada", "#mensagens"
	}
	body := subject + ".\r\n\r\nAcesse Minhas tags para conferir os detalhes.\r\n" + a.Origin + "/minhas/" + notice.PublicID + section + "\r\n"
	if err = a.Send(ctx, notice.Email, "PTAG | "+subject, body); err != nil {
		return false, err
	}
	return true, db.Exec("UPDATE tag_notifications SET delivered_at=now() WHERE id=?", notice.ID).Error
}
