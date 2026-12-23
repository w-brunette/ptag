package web

import (
	"context"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/w-brunette/ptag/src/internal/access"
	"github.com/w-brunette/ptag/src/internal/admin"
	"github.com/w-brunette/ptag/src/internal/pix"
	"github.com/w-brunette/ptag/src/tags"
)

func TestAdminPostgres(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	const origin = "http://example.test"
	const operator = "admin@example.org"
	const customer = "cliente@example.org"
	var code string
	auth := access.Service{DB: db, Deliver: func(_ context.Context, addr, token string) error { code = token; return nil }}
	login := func(email string) string {
		if err := auth.Request(ctx, email, ""); err != nil {
			t.Fatal(err)
		}
		session, _, err := auth.Confirm(ctx, code, "Cliente Teste")
		if err != nil {
			t.Fatal(err)
		}
		return session
	}
	operatorSession := login(operator)
	var recipient pix.Recipient
	server := func(address string) *echo.Echo {
		e := echo.New()
		e.Use(Security(origin, netip.Addr{}))
		Digital{Pix: recipient, Access: auth, Tags: tags.New(db), AdminEmail: address}.Register(e)
		return e
	}
	e := server(operator)
	request := func(session, path string, form url.Values, status int) string {
		t.Helper()
		method := "GET"
		if form != nil {
			method = "POST"
		}
		r := httptest.NewRequest(method, origin+path, strings.NewReader(form.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		r.Header.Set("Origin", origin)
		if session != "" {
			r.Header.Set("Cookie", "ptag_session="+session)
		}
		w := httptest.NewRecorder()
		e.ServeHTTP(w, r)
		if w.Code != status {
			t.Fatalf("%s %s status %d, esperado %d: %.180s", method, path, w.Code, status, w.Body.String())
		}
		if status == 200 && w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal("cache privado")
		}
		return w.Body.String()
	}
	get := func(path string) string { t.Helper(); return request(operatorSession, path, nil, 200) }
	request("", "/admin", nil, 303)
	if !strings.Contains(get("/minhas"), "Painel administrativo") {
		t.Fatal("atalho ausente")
	}
	code = ""
	request(operatorSession, "/admin/convites", url.Values{"email": {customer}}, 303)
	if code == "" || strings.Contains(get("/admin"), customer) {
		t.Fatal("convite não confirmado")
	}
	session, _, err := auth.Confirm(ctx, code, "Cliente Teste")
	if err != nil {
		t.Fatal(err)
	}
	id, err := auth.Owner(ctx, session)
	if err != nil {
		t.Fatal(err)
	}
	path := "/admin/clientes/" + id
	request(session, "/admin", nil, 403)
	request(session, "/admin/clientes", nil, 403)
	if !strings.Contains(get("/admin/clientes"), customer) || strings.Contains(get("/admin"), customer) {
		t.Fatal("lista e visão geral devem ser separadas")
	}
	request(session, path, nil, 403)
	request(session, path+"/plano", url.Values{}, 403)
	request(session, path+"/pagamentos", url.Values{}, 403)
	if strings.Contains(request(session, "/minhas", nil, 200), "Painel administrativo") {
		t.Fatal("atalho indevido")
	}
	if !strings.Contains(get("/admin?q=CLIENTE"), customer) || strings.Contains(get("/admin?plano=pessoal"), customer) {
		t.Fatal("busca incorreta")
	}
	if _, err = tags.New(db).Manager.IssueQR(ctx, id, "produto", "teste"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(get(path), "Tags do cliente · 1") {
		t.Fatal("tag ausente")
	}
	future := time.Now().UTC().AddDate(0, 1, 0).Format("2006-01-02")
	activate := url.Values{"ate": {future}, "avisar": {"sim"}}
	request(operatorSession, path+"/plano", activate, 303)
	request(operatorSession, path+"/plano", activate, 409)
	if !strings.Contains(get("/admin?plano=pessoal"), customer) || !strings.Contains(get(path), "Alterar vigência") {
		t.Fatal("assinatura ausente")
	}
	sent := 0
	alerts := access.Alerts{DB: db, Origin: origin, Send: func(_ context.Context, to, subject, body string) error {
		if to != customer || !strings.Contains(body, origin+"/minhas") {
			t.Fatal("aviso incorreto")
		}
		sent++
		return nil
	}}
	deliver := func(want bool) {
		t.Helper()
		if ok, err := alerts.NextPlanNotice(ctx); err != nil || ok != want {
			t.Fatal("aviso", err, ok)
		}
	}
	deliver(true)
	deliver(false)
	if err = db.Exec("UPDATE plan_notices SET next_attempt=now() WHERE kind='expiring'").Error; err != nil {
		t.Fatal(err)
	}
	deliver(true)
	today := time.Now().In(saoPaulo).Format("2006-01-02")
	payment := url.Values{"data": {today}, "meio": {"Pix"}, "valor": {"29,90"}, "referencia": {"ID-123"}}
	request(operatorSession, path+"/pagamentos", payment, 303)
	request(operatorSession, path+"/pagamentos", payment, 409)
	payment.Set("valor", "-1")
	request(operatorSession, path+"/pagamentos", payment, 422)
	if !strings.Contains(get("/admin/pagamentos"), "R$ 29,90 recebidos") || !strings.Contains(get(path), "ID-123") {
		t.Fatal("pagamento ausente")
	}
	store := admin.Store{DB: db}
	month := today[:7] + "-01"
	m, err := store.Overview(ctx, month)
	if err != nil || m.Personal != 1 || m.Free != 1 || m.Payers != 1 || m.Revenue != 2990 || m.Tags != 1 {
		t.Fatal(m, err)
	}
	void := url.Values{"pagamento": {"1"}}
	request(session, path+"/anular", void, 403)
	request(operatorSession, path+"/anular", void, 303)
	request(operatorSession, path+"/anular", void, 404)
	if !strings.Contains(get("/admin/pagamentos"), "R$ 0,00 recebidos") || !strings.Contains(get(path), "Anulado por") {
		t.Fatal("anulação incorreta")
	}
	soon := time.Now().UTC().AddDate(0, 0, 3).Format("2006-01-02")
	request(operatorSession, path+"/plano", url.Values{"ate": {soon}, "anterior": {future}, "avisar": {"sim"}}, 303)
	if !strings.Contains(get("/admin?plano=vencendo"), customer) {
		t.Fatal("vencimento ausente")
	}
	request(operatorSession, path+"/plano", url.Values{"cancelar": {"sim"}, "anterior": {soon}, "avisar": {"sim"}}, 303)
	deliver(true)
	deliver(false)
	if sent != 3 || !strings.Contains(get(path), "Retorno ao gratuito") {
		t.Fatal("cancelamento incorreto")
	}
	t.Run("AssinaturaPix", func(t *testing.T) {
		const checkout = "/minhas/assinatura"
		create := url.Values{"acao": {"assinar"}, "periodo": {"mensal"}, "valor": {"0,01"}}
		if html := request(session, checkout, nil, 200); !strings.Contains(html, "indisponível") || !strings.Contains(html, `disabled aria-describedby="pix-unavailable">Gerar QR Code Pix`) {
			t.Fatal("Pix sem configuração")
		}
		request(session, checkout, create, 503)
		recipient, err = pix.New("pix@example.org", "Loja", "Sao Paulo")
		if err != nil {
			t.Fatal(err)
		}
		e = server(operator)
		request("", checkout, nil, 303)
		if !strings.Contains(request(session, checkout, nil, 200), `value="assinar">Gerar QR Code Pix`) {
			t.Fatal("botão Pix deveria estar habilitado")
		}
		request(session, "/admin/assinaturas", nil, 403)
		request(session, checkout, url.Values{"acao": {"assinar"}, "periodo": {"outro"}}, 400)
		request(session, checkout, create, 303)
		request(session, checkout, create, 303)
		order, err := store.Order(ctx, id)
		if err != nil || order.AmountCents != 990 || order.Months != 1 {
			t.Fatal(order, err)
		}
		body := request(session, checkout, nil, 200)
		if !strings.Contains(body, recipient.Payload(order.Txid, 990)) || !strings.Contains(body, "data:image/png;base64,") {
			t.Fatal("Pix ausente")
		}
		update := url.Values{"acao": {"cancelar"}, "pedido": {order.Txid}}
		request(operatorSession, checkout, update, 404)
		request(session, checkout, update, 303)
		create.Set("periodo", "anual")
		request(session, checkout, create, 303)
		order, err = store.Order(ctx, id)
		if err != nil || order.AmountCents != 9990 || order.Months != 12 {
			t.Fatal(order, err)
		}
		update.Set("pedido", order.Txid)
		if !strings.Contains(get("/admin/assinaturas?status=aguardando"), order.Txid) || strings.Contains(get("/admin/assinaturas?status=conferir"), order.Txid) {
			t.Fatal("filtro antes do aviso")
		}
		request(operatorSession, "/admin/assinaturas?status=invalido", nil, 400)
		if html := request(session, "/minhas", nil, 200); !strings.Contains(html, "Aguardando pagamento ou aviso") || !strings.Contains(html, "Pix · R$ 99,90") {
			t.Fatal("pedido Pix ausente na área do cliente")
		}
		update.Set("acao", "informar")
		request(session, checkout, update, 303)
		if !strings.Contains(request(session, "/minhas", nil, 200), "Aguarde a conferência e não pague novamente") || strings.Contains(get("/minhas"), "Ver pedido Pix") {
			t.Fatal("aviso de pagamento incorreto na área do cliente")
		}
		dashboard := get("/admin")

		if !strings.Contains(dashboard, "#pedido-"+order.Txid) || !strings.Contains(dashboard, "R$ 99,90 informados") {
			t.Fatal("aviso ou valor ausente no painel")
		}
		if strings.Contains(get("/admin/assinaturas?status=aguardando"), order.Txid) || !strings.Contains(get("/admin/assinaturas?status=conferir"), "pedido-"+order.Txid) {
			t.Fatal("filtro depois do aviso")
		}
		if !strings.Contains(get("/admin/assinaturas"), order.Txid) || !strings.Contains(request(session, checkout, nil, 200), "Não pague novamente") {
			t.Fatal("status do pedido")
		}
		if plan, err := tags.New(db).Manager.Plan(ctx, id); err != nil || plan.Active {
			t.Fatal("ativação indevida", err)
		}
		confirm := url.Values{"pedido": {order.Txid}, "referencia": {"PIX-01"}, "data": {today}}
		request(session, path+"/pix", confirm, 403)
		request(operatorSession, path+"/pix", confirm, 303)
		if strings.Contains(request(session, "/minhas", nil, 200), "Ver pedido Pix") {
			t.Fatal("pedido confirmado ainda aparece para o cliente")
		}
		if html := get("/admin"); strings.Contains(html, order.Txid) || !strings.Contains(html, "R$ 99,90 recebidos") || !strings.Contains(html, "Nenhum aviso de pagamento pendente") {
			t.Fatal("Pix confirmado ainda pendente")
		}
		request(operatorSession, path+"/pix", confirm, 409)
		plan, err := tags.New(db).Manager.Plan(ctx, id)
		if err != nil || !plan.Active || !strings.Contains(get("/admin/pagamentos"), "R$ 99,90 recebidos") {
			t.Fatal(plan, err)
		}
		create.Set("periodo", "mensal")
		request(session, checkout, create, 303)
		order, err = store.Order(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		confirm.Set("pedido", order.Txid)
		request(operatorSession, path+"/pix", confirm, 409)
		confirm.Set("referencia", "PIX-02")
		request(operatorSession, path+"/pix", confirm, 303)
		renewed, err := tags.New(db).Manager.Plan(ctx, id)
		if err != nil || !renewed.Until.After(*plan.Until) || !strings.Contains(get("/admin/pagamentos"), "R$ 109,80 recebidos") {
			t.Fatal(renewed, err)
		}
	})
	e = server("")
	request(operatorSession, "/admin", nil, 404)
}
