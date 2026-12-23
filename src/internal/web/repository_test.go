package web

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/w-brunette/ptag/src/internal/access"
	"github.com/w-brunette/ptag/src/internal/admin"
	"github.com/w-brunette/ptag/src/internal/web/views"
)

// Use the same isolated schema as the HTTP tests. Force failure at the last
// write of each transaction, then retry with the original link or order.
func TestRepositoryRollbackPostgres(t *testing.T) {
	db := testDB(t)
	ctx := t.Context()
	exec := func(query string) {
		t.Helper()
		if err := db.Exec(query).Error; err != nil {
			t.Fatal(err)
		}
	}
	empty := func(query string) {
		t.Helper()
		var count int
		if err := db.Raw(query).Scan(&count).Error; err != nil || count != 0 {
			t.Fatalf("%s: %d, %v", query, count, err)
		}
	}

	var link string
	auth := access.New(db, "", func(_ context.Context, _, code string) error { link = code; return nil })
	if err := auth.Request(ctx, "cliente@example.org", "produto"); err != nil {
		t.Fatal(err)
	}
	exec("ALTER TABLE customer_sessions ADD CONSTRAINT reject_session CHECK (false)")
	session, id, err := auth.Confirm(ctx, link, "Cliente")
	if err == nil || !strings.Contains(err.Error(), "reject_session") || session != "" || id != "" {
		t.Fatalf("falha de sessão inesperada: %v", err)
	}
	empty("SELECT count(*) FROM customers")
	empty("SELECT count(*) FROM tags")
	empty("SELECT count(*) FROM access_links WHERE used_at IS NOT NULL")
	exec("ALTER TABLE customer_sessions DROP CONSTRAINT reject_session")
	session, id, err = auth.Confirm(ctx, link, "Cliente")
	if err != nil || session == "" || id == "" {
		t.Fatalf("nova tentativa de login: %v", err)
	}
	owner, err := auth.Owner(ctx, session)
	if err != nil {
		t.Fatal(err)
	}

	var actor string
	if err := db.Raw("INSERT INTO customers(email) VALUES('admin@example.org') RETURNING id").Scan(&actor).Error; err != nil {
		t.Fatal(err)
	}
	billing := admin.New(db, "admin@example.org")
	if err := billing.Subscribe(ctx, owner, "mensal"); err != nil {
		t.Fatal(err)
	}
	order, err := billing.Order(ctx, owner)
	if err != nil {
		t.Fatal(err)
	}
	in := admin.PixConfirmation{Txid: order.Txid, Reference: "PIX-ROLLBACK", PaidOn: time.Now().In(views.SaoPaulo).Format(time.DateOnly)}
	exec("ALTER TABLE subscription_orders ADD CONSTRAINT reject_settlement CHECK (payment_id IS NULL)")
	if err := billing.ConfirmPix(ctx, actor, owner, in); err == nil || !strings.Contains(err.Error(), "reject_settlement") {
		t.Fatalf("falha no fechamento do pedido: %v", err)
	}
	empty("SELECT count(*) FROM manual_payments")
	empty("SELECT count(*) FROM customers WHERE personal_until IS NOT NULL")
	empty("SELECT count(*) FROM plan_changes")
	empty("SELECT count(*) FROM plan_notices")
	exec("ALTER TABLE subscription_orders DROP CONSTRAINT reject_settlement")
	if err := billing.ConfirmPix(ctx, actor, owner, in); err != nil {
		t.Fatalf("nova tentativa de confirmação: %v", err)
	}
}
