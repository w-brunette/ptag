package web

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/w-brunette/ptag/src/internal/admin"
	"github.com/w-brunette/ptag/src/internal/web/views"
	"github.com/w-brunette/ptag/src/tags"
)

func TestPlanValidity(t *testing.T) {
	until := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		active, plus bool
		days         int
		message      string
	}{
		{true, true, 8, "Faltam 8 dias"}, {true, false, 8, "Faltam 8 dias"}, {true, false, 7, "Faltam 7 dias"}, {true, false, 1, "Vence amanhã"}, {true, false, 0, "Vence hoje"}, {false, false, 0, "Plano Proteção vencido"},
	} {
		for _, screen := range []string{"dashboard", "subscription"} {
			a := views.Subscription{Plan: tags.Plan{Active: tc.active, Plus: tc.plus, Until: &until, DaysLeft: tc.days}}
			var data any = a
			if screen == "dashboard" {
				data = views.Dashboard{Subscription: a}
			}
			var b strings.Builder
			if err := pages.execute(&b, "customer/"+screen, data, views.Session{}); err != nil {
				t.Fatal(err)
			}
			body := b.String()
			for _, want := range []string{tc.message, "31/12/2026 às 21:00", "Renovar"} {
				if !strings.Contains(body, want) {
					t.Errorf("%s: faltou %s", screen, want)
				}
			}
			if screen == "subscription" {
				cards := strings.Split(body, `<article class="plan-card`)
				active := 1
				if tc.active {
					active = 2
				}
				if tc.active && tc.plus {
					active = 3
				}
				if len(cards) != 4 || strings.Count(body, `class="active-badge"`) != 1 || strings.Count(body, " current-plan") != 1 || !strings.HasPrefix(cards[active], " current-plan") || !strings.Contains(cards[active], `class="active-badge"`) {
					t.Fatal("apenas o cartão do plano vigente deve ter destaque e selo", tc)
				}
			}
			if strings.Contains(body, "validity ending") != (tc.active && tc.days <= 7) {
				t.Error("destaque incorreto", tc)
			}
			if screen == "dashboard" && !strings.Contains(body, `href="/minhas/assinatura#renovar"`) {
				t.Error("link de renovação ausente")
			}
		}
	}
}

func TestPlanCountdownPostgres(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	var id string
	if err := db.Raw("INSERT INTO customers(email) VALUES ('prazo@example.org') RETURNING id").Scan(&id).Error; err != nil {
		t.Fatal(err)
	}
	manager := tags.New(db)
	for _, days := range []int{8, 1, 0, -1} {
		if err := db.Exec(`UPDATE customers SET personal_until=((now() AT TIME ZONE 'America/Sao_Paulo')::date + ?::int + time '23:59:59.999999') AT TIME ZONE 'America/Sao_Paulo' WHERE id=?`, days, id).Error; err != nil {
			t.Fatal(err)
		}
		plan, err := manager.Plan(ctx, id)
		if err != nil || plan.DaysLeft != max(0, days) || plan.Active != (days >= 0) || plan.StartedAt != nil {
			t.Fatal(plan, err)
		}
	}

	store := admin.New(db, "")
	previous, err := manager.Plan(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	first := time.Now().UTC().AddDate(0, 1, 0).Format("2006-01-02")
	if err := store.SetPlan(ctx, id, id, previous.Until.UTC().Format("2006-01-02"), first, false); err != nil {
		t.Fatal(err)
	}
	active, err := manager.Plan(ctx, id)
	if err != nil || active.StartedAt == nil {
		t.Fatal(active, err)
	}
	if err := store.SetPlan(ctx, id, id, first, time.Now().UTC().AddDate(0, 2, 0).Format("2006-01-02"), false); err != nil {
		t.Fatal(err)
	}
	renewed, err := manager.Plan(ctx, id)
	if err != nil || renewed.StartedAt == nil || !renewed.StartedAt.Equal(*active.StartedAt) || renewed.DaysLeft <= active.DaysLeft {
		t.Fatal(renewed, err)
	}
}
