package application

import (
	"context"
	"log/slog"
	"time"

	"github.com/w-brunette/ptag/src/internal/access/internal/repository"
)

type Alerts struct {
	notices repository.Notifications
	Origin  string
	Send    func(context.Context, string, string, string) error
}

func NewAlerts(notices repository.Notifications, origin string, send func(context.Context, string, string, string) error) Alerts {
	return Alerts{notices: notices, Origin: origin, Send: send}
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
	notice, err := a.notices.ClaimTagNotice(ctx)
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
	return true, a.notices.MarkTagDelivered(ctx, notice.ID)
}
