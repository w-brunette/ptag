package access

import (
	"context"
	"time"
)

// NextPlanNotice only delivers notices for the latest, still applicable change.
func (a Alerts) NextPlanNotice(ctx context.Context) (bool, error) {
	var notice struct {
		ID          int64
		Kind, Email string
		IsTrial     bool
		Until       *time.Time
	}
	db := a.DB.WithContext(ctx)
	err := db.Raw(`WITH candidate AS (
 SELECT n.id,c.email,h.new_until,h.is_trial FROM plan_notices n
 JOIN plan_changes h ON h.id=n.change_id
 JOIN customers c ON c.id=h.customer_id
 WHERE n.delivered_at IS NULL AND n.attempts<5 AND n.next_attempt<=now()
 AND c.personal_until IS NOT DISTINCT FROM h.new_until
 AND (h.new_until IS NULL OR h.new_until>now())
 AND NOT EXISTS(SELECT 1 FROM plan_changes later WHERE later.customer_id=h.customer_id AND later.id>h.id)
 ORDER BY n.next_attempt,n.id LIMIT 1 FOR UPDATE OF n SKIP LOCKED
 ) UPDATE plan_notices n SET attempts=attempts+1,next_attempt=now()+interval '1 minute'*(attempts+1)
 FROM candidate WHERE candidate.id=n.id RETURNING n.id,n.kind,candidate.email,candidate.is_trial,candidate.new_until AS until`).Scan(&notice).Error
	if err != nil || notice.ID == 0 {
		return false, err
	}
	subject := "Seu plano Proteção está ativo"
	body := "Sua conta voltou ao plano gratuito. Seus QR Codes continuam funcionando."
	if notice.Until != nil {
		if notice.Kind == "expiring" {
			subject = "Seu plano Proteção está perto do vencimento"
		}
		body = "Seu plano Proteção fica ativo até " + notice.Until.UTC().Format("02/01/2006") + " às 00h UTC. Não há renovação automática."
		if notice.IsTrial {
			subject = "Seu teste gratuito de 7 dias começou"
			body = "O plano Proteção está liberado gratuitamente até " + notice.Until.UTC().Format("02/01/2006 às 15:04") + " UTC. Sem cobrança automática."
		}
	} else {
		subject = "Cancelamento do plano Proteção"
	}
	if err = a.Send(ctx, notice.Email, "PTAG | "+subject, body+"\r\n\r\nVisão geral: "+a.Origin+"/minhas\r\n"); err != nil {
		return false, err
	}
	return true, db.Exec("UPDATE plan_notices SET delivered_at=now() WHERE id=?", notice.ID).Error
}
