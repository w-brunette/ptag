package application

import (
	"context"
)

// NextPlanNotice only delivers notices for the latest, still applicable change.
func (a Alerts) NextPlanNotice(ctx context.Context) (bool, error) {
	notice, err := a.notices.ClaimPlanNotice(ctx)
	if err != nil || notice.ID == 0 {
		return false, err
	}
	plan := "Proteção"
	if notice.Plus {
		plan += " Plus"
	}
	subject := "Seu plano " + plan + " está ativo"
	body := "Sua conta voltou ao plano gratuito. Seus QR Codes continuam funcionando."
	if notice.Until != nil {
		if notice.Kind == "expiring" {
			subject = "Seu plano " + plan + " está perto do vencimento"
		}
		body = "Seu plano " + plan + " fica ativo até " + notice.Until.UTC().Format("02/01/2006") + " às 00h UTC. Não há renovação automática."
		if notice.IsTrial {
			subject = "Seu teste gratuito de 7 dias começou"
			body = "O plano Proteção está liberado gratuitamente até " + notice.Until.UTC().Format("02/01/2006 às 15:04") + " UTC. Sem cobrança automática."
		}
	} else {
		subject = "Cancelamento do plano " + plan
	}
	if err = a.Send(ctx, notice.Email, "PTAG | "+subject, body+"\r\n\r\nVisão geral: "+a.Origin+"/minhas\r\n"); err != nil {
		return false, err
	}
	return true, a.notices.MarkPlanDelivered(ctx, notice.ID)
}
