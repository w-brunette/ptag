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
	"github.com/w-brunette/ptag/src/internal/documents"
	"github.com/w-brunette/ptag/src/internal/pix"
	"github.com/w-brunette/ptag/src/internal/web/views"
	"github.com/w-brunette/ptag/src/tags"
)

func TestAdminPostgres(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	const origin = "http://example.test"
	const operator = "admin@example.org"
	const customer = "cliente@example.org"
	var code string
	sendLink := func(_ context.Context, addr, token string) error { code = token; return nil }
	auth := access.New(db, operator, sendLink)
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
		Register(e, tags.New(db))
		Digital{Documents: documents.Renderer{}, Pix: recipient, Access: access.New(db, address, sendLink), Tags: tags.New(db), Admin: admin.New(db, address)}.Register(e)
		return e
	}
	e := server(operator)
	var location string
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
		location = w.Header().Get("Location")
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
	for _, route := range []string{"/", "/minhas", "/minhas/tags", "/entrar", "/minhas/assinatura"} {
		request(operatorSession, route, nil, 303)
		if location != "/admin" {
			t.Fatal("admin fora do painel", route, location)
		}
	}
	request(operatorSession, "/minhas/nova", url.Values{}, 403)
	request("", "/acesso", url.Values{"email": {operator}, "modelo": {"produto"}}, 200)
	request("", "/confirmar", url.Values{"codigo": {code}}, 303)
	if location != "/admin" {
		t.Fatal("destino após login", location)
	}
	var tagCount int
	if err := db.Raw("SELECT count(*) FROM tags").Scan(&tagCount).Error; err != nil || tagCount != 0 {
		t.Fatal("emissão indevida no login", err)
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
	request(session, "/admin/recebimentos", nil, 403)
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
	if _, err = tags.New(db).IssueQR(ctx, id, "produto", "teste"); err != nil {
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
	alerts := access.NewAlerts(db, origin, func(_ context.Context, to, subject, body string) error {
		if to != customer || !strings.Contains(body, origin+"/minhas") {
			t.Fatal("aviso incorreto")
		}
		sent++
		return nil
	})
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
	today := time.Now().In(views.SaoPaulo).Format("2006-01-02")
	payment := url.Values{"data": {today}, "meio": {"Pix"}, "valor": {"29,90"}, "referencia": {"ID-123"}}
	request(operatorSession, path+"/pagamentos", payment, 303)
	request(operatorSession, path+"/pagamentos", payment, 409)
	payment.Set("valor", "-1")
	request(operatorSession, path+"/pagamentos", payment, 422)
	if !strings.Contains(get("/admin/pagamentos"), "R$ 29,90 recebidos") || !strings.Contains(get(path), "ID-123") {
		t.Fatal("pagamento ausente")
	}
	store := admin.New(db, "")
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
	if !strings.Contains(get("/admin/recebimentos"), "R$ 0,00 recebidos") {
		t.Fatal("recebimento anulado incluído no relatório")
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
	t.Run("TesteGratis", func(t *testing.T) {
		if err := db.SavePoint("before_trial").Error; err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if err := db.RollbackTo("before_trial").Error; err != nil {
				t.Error(err)
			}
		})
		const ask = "/minhas/teste"
		const queue = "/admin/testes"
		post := url.Values{}
		request("", ask, post, 303)
		request(session, queue, nil, 403)
		offer := request(session, "/minhas", nil, 200)
		if !strings.Contains(offer, "Ativar 7 dias grátis") {
			t.Fatal("oferta ausente")
		}
		request(session, ask, post, 303)
		request(session, ask, post, 303)
		if list := get(queue); strings.Count(list, customer) != 1 || !strings.Contains(list, "Sem assinatura confirmada") || !strings.Contains(get("/admin"), "Testes grátis ativados") {
			t.Fatal("histórico de testes incorreto")
		}
		p, err := tags.New(db).Plan(ctx, id)
		if err != nil || !p.Active || p.Until == nil || p.StartedAt == nil || p.Until.Sub(*p.StartedAt) != 168*time.Hour {
			t.Fatal("vigência incorreta", p, err)
		}
		active := request(session, "/minhas", nil, 200)
		if !strings.Contains(active, "trial-banner") || !strings.Contains(request(session, "/minhas/assinatura", nil, 200), "trial-banner") || !strings.Contains(get(path), "Proteção · em teste") {
			t.Fatal("estado após ativação")
		}
		trialAlerts := access.NewAlerts(db, origin, func(_ context.Context, to, subject, body string) error {
			if to != customer || !strings.Contains(subject, "teste gratuito") || !strings.Contains(body, p.Until.UTC().Format("02/01/2006 às 15:04")) {
				t.Fatal("confirmação incorreta")
			}
			return nil
		})
		if ok, err := trialAlerts.NextPlanNotice(ctx); err != nil || !ok {
			t.Fatal("e-mail do teste", err)
		}
		if !strings.Contains(get("/admin/pagamentos"), "R$ 0,00 recebidos") {
			t.Fatal("teste gerou receita")
		}
		store := admin.New(db, "")
		if err := store.Subscribe(ctx, id, "anual"); err != nil {
			t.Fatal(err)
		}
		order, err := store.Order(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		request(operatorSession, path+"/pix", url.Values{"pedido": {order.Txid}, "referencia": {"TESTE-PIX"}, "data": {today}}, 303)
		paid, err := tags.New(db).Plan(ctx, id)
		if err != nil || !paid.Active || !paid.Until.After(*p.Until) || strings.Contains(request(session, "/minhas", nil, 200), "trial-banner") {
			t.Fatal("conversão do teste em assinatura", err)
		}
		if !strings.Contains(get(queue), "Assinou") || !strings.Contains(get("/admin"), "Conversões em assinaturas Pix · 1") {
			t.Fatal("conversão ausente")
		}
		expiredSession := login("teste-vencido@example.org")
		expiredID, err := auth.Owner(ctx, expiredSession)
		if err != nil {
			t.Fatal(err)
		}
		if err := db.Exec("UPDATE customers SET trial_requested_at=now() WHERE id=?", expiredID).Error; err != nil {
			t.Fatal(err)
		}
		request(expiredSession, ask, post, 303)
		if err := db.Exec("UPDATE customers SET trial_until=now(), personal_until=now() WHERE id=?", expiredID).Error; err != nil {
			t.Fatal(err)
		}
		request(expiredSession, ask, post, 303)
		if html := request(expiredSession, "/minhas", nil, 200); strings.Contains(html, "trial-banner") || strings.Contains(html, "Ativar 7 dias grátis") || !strings.Contains(html, "Plano Proteção vencido") {
			t.Fatal("teste vencido")
		}
	})
	t.Run("AssinaturaPix", func(t *testing.T) {
		const checkout = "/minhas/assinatura"
		create := url.Values{"acao": {"assinar"}, "periodo": {"anual"}, "valor": {"0,01"}}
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
		request(session, checkout, url.Values{"acao": {"assinar"}, "periodo": {"mensal"}}, 400)
		request(session, checkout, create, 303)
		request(session, checkout, create, 303)
		order, err := store.Order(ctx, id)
		if err != nil || order.AmountCents != 5990 || order.Months != 12 {
			t.Fatal(order, err)
		}
		body := request(session, checkout, nil, 200)
		if !strings.Contains(body, recipient.Payload(order.Txid, 5990)) || !strings.Contains(body, "data:image/png;base64,") {
			t.Fatal("Pix ausente")
		}
		update := url.Values{"acao": {"cancelar"}, "pedido": {order.Txid}}
		request(operatorSession, checkout, update, 403)
		request(session, checkout, update, 303)

		request(session, checkout, create, 303)
		order, err = store.Order(ctx, id)
		if err != nil || order.AmountCents != 5990 || order.Months != 12 {
			t.Fatal(order, err)
		}
		update.Set("pedido", order.Txid)
		if !strings.Contains(get("/admin/assinaturas?status=aguardando"), order.Txid) || strings.Contains(get("/admin/assinaturas?status=conferir"), order.Txid) {
			t.Fatal("filtro antes do aviso")
		}
		request(operatorSession, "/admin/assinaturas?status=invalido", nil, 400)
		if html := request(session, "/minhas", nil, 200); !strings.Contains(html, "Aguardando pagamento ou aviso") || !strings.Contains(html, "Pix · R$ 59,90") {
			t.Fatal("pedido Pix ausente na área do cliente")
		}
		update.Set("acao", "informar")
		request(session, checkout, update, 303)
		if !strings.Contains(request(session, "/minhas", nil, 200), "Aguarde a conferência e não pague novamente") || strings.Contains(get("/admin"), "Ver pedido Pix") {
			t.Fatal("aviso de pagamento incorreto na área do cliente")
		}
		dashboard := get("/admin")

		if !strings.Contains(dashboard, "#pedido-"+order.Txid) || !strings.Contains(dashboard, "R$ 59,90 informados") {
			t.Fatal("aviso ou valor ausente no painel")
		}
		if strings.Contains(get("/admin/assinaturas?status=aguardando"), order.Txid) || !strings.Contains(get("/admin/assinaturas?status=conferir"), "pedido-"+order.Txid) {
			t.Fatal("filtro depois do aviso")
		}
		if !strings.Contains(get("/admin/assinaturas"), order.Txid) || !strings.Contains(request(session, checkout, nil, 200), "Não pague novamente") {
			t.Fatal("status do pedido")
		}
		if plan, err := tags.New(db).Plan(ctx, id); err != nil || plan.Active {
			t.Fatal("ativação indevida", err)
		}
		confirm := url.Values{"pedido": {order.Txid}, "referencia": {"PIX-01"}, "data": {today}}
		request(session, path+"/pix", confirm, 403)
		request(operatorSession, path+"/pix", confirm, 303)
		if html := request(session, "/minhas", nil, 200); strings.Contains(html, "Ver pedido Pix") || strings.Contains(html, "trial-banner") {
			t.Fatal("pedido confirmado ainda aparece para o cliente")
		}
		if html := get("/admin"); strings.Contains(html, order.Txid) || !strings.Contains(html, "R$ 59,90 recebidos") || !strings.Contains(html, "Nenhum aviso de pagamento pendente") {
			t.Fatal("Pix confirmado ainda pendente")
		}
		request(operatorSession, path+"/pix", confirm, 409)
		plan, err := tags.New(db).Plan(ctx, id)
		if err != nil || !plan.Active || !strings.Contains(get("/admin/pagamentos"), "R$ 59,90 recebidos") {
			t.Fatal(plan, err)
		}

		request(session, checkout, create, 303)
		order, err = store.Order(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		confirm.Set("pedido", order.Txid)
		request(operatorSession, path+"/pix", confirm, 409)
		confirm.Set("referencia", "PIX-02")
		request(operatorSession, path+"/pix", confirm, 303)
		renewed, err := tags.New(db).Plan(ctx, id)
		if err != nil || !renewed.Until.After(*plan.Until) || !strings.Contains(get("/admin/pagamentos"), "R$ 119,80 recebidos") {
			t.Fatal(renewed, err)
		}
		if !strings.Contains(get("/admin/recebimentos"), "R$ 119,80 recebidos") {
			t.Fatal("total de Pix confirmados incorreto")
		}
		if !strings.Contains(request(session, checkout+"?plano=plus", nil, 200), `value="anual-plus"`) {
			t.Fatal("seleção do Plus")
		}
		request(session, checkout, url.Values{"acao": {"assinar"}, "periodo": {"anual-plus"}}, 303)
		order, err = store.Order(ctx, id)
		if err != nil || !order.Plus || order.AmountCents != 16900 || !strings.Contains(request(session, checkout, nil, 200), recipient.Payload(order.Txid, 16900)) {
			t.Fatal(order, err)
		}
		confirm.Set("pedido", order.Txid)
		confirm.Set("referencia", "PIX-03")
		request(operatorSession, path+"/pix", confirm, 303)
		plus, err := tags.New(db).Plan(ctx, id)
		if err != nil || !plus.Active || !plus.Plus || !plus.Until.After(*renewed.Until) {
			t.Fatal(plus, err)
		}
		request(session, checkout, create, 409)
	})
	t.Run("AcessoComoCliente", func(t *testing.T) {
		opID, err := auth.Owner(ctx, operatorSession)
		if err != nil {
			t.Fatal(err)
		}
		start := path + "/acessar"

		post := url.Values{}
		if strings.Contains(get("/admin/clientes"), operator) || !strings.Contains(get(path), start) {
			t.Fatal("lista de clientes ou opção de acesso incorreta")
		}
		request(session, start, post, 403)
		request(session, "/admin/voltar", post, 403)
		request(operatorSession, "/admin/clientes/"+opID+"/acessar", post, 403)
		request(operatorSession, "/admin/clientes/11111111-1111-4111-8111-111111111111/acessar", post, 404)
		request(operatorSession, start, post, 303)
		if location != "/minhas" {
			t.Fatal(location)
		}
		acting := get("/minhas")
		if !strings.Contains(acting, customer) || !strings.Contains(acting, "Voltar ao painel") || !strings.Contains(get("/minhas/tags"), "/minhas/nova?como="+id) || !strings.Contains(get("/minhas/assinatura"), "/minhas/assinatura?como="+id) {
			t.Fatal("contexto do cliente incorreto")
		}
		if strings.Contains(request(session, "/minhas", nil, 200), "Voltar ao painel") {
			t.Fatal("sessão do cliente alterada")
		}
		request(operatorSession, "/admin", nil, 403)
		request(operatorSession, start, post, 403)
		request(operatorSession, path+"/plano", post, 403)
		otherSession := login(operator)
		request(otherSession, "/minhas", nil, 303)
		if location != "/admin" {
			t.Fatal("outra sessão afetada")
		}
		request(operatorSession, "/minhas/teste?como="+opID, post, 409)
		request(operatorSession, "/minhas/teste", post, 409)
		request(operatorSession, "/minhas/nova?como="+id, url.Values{"pedido": {"suporte"}, "modelo": {"outro"}}, 303)
		newTag := strings.TrimSuffix(location, "/editar")
		request(session, newTag, nil, 200)
		request(operatorSession, newTag, nil, 200)
		request(operatorSession, "/admin/voltar", post, 303)
		if location != path {
			t.Fatal(location)
		}
		request(operatorSession, "/minhas", nil, 303)
		request(operatorSession, newTag, nil, 303)
		request(operatorSession, "/minhas/nova?como="+id, post, 403)
		var ended int
		if err := db.Raw("SELECT count(*) FROM admin_impersonations WHERE admin_id=? AND customer_id=? AND ended_at IS NOT NULL", opID, id).Scan(&ended).Error; err != nil || ended != 1 {
			t.Fatal("auditoria ausente", err)
		}
		request(otherSession, start, post, 303)
		if err := db.Exec("UPDATE admin_impersonations SET started_at=now()-interval '31 min',expires_at=now() WHERE session_digest IS NOT NULL").Error; err != nil {
			t.Fatal(err)
		}
		request(otherSession, "/minhas", nil, 303)
		request(otherSession, start, post, 303)
		request(otherSession, "/sair", post, 303)
		request(otherSession, "/admin", nil, 303)
		if location != "/entrar" {
			t.Fatal("logout não encerrou a sessão")
		}
	})

	t.Run("Recebimentos", func(t *testing.T) {
		const report = "/admin/recebimentos"
		request(operatorSession, report+"?inicio=2025-03-01&fim=2025-02-28", nil, 400)
		request(operatorSession, report+"?inicio=2025-02-29", nil, 400)
		if err := db.Exec(`WITH clients AS (
 INSERT INTO customers(email) SELECT 'relatorio' || n || '@example.org' FROM generate_series(1,26) n
 RETURNING id,email)
 INSERT INTO manual_payments(customer_id,admin_id,amount_cents,method,reference,paid_on)
 SELECT c.id,a.id,100,'Pix',c.email || d.day,d.day FROM clients c CROSS JOIN customers a
 CROSS JOIN (VALUES (date '2024-01-31'),(date '2024-02-01'),(date '2024-02-02')) d(day)
 WHERE a.email=?`, operator).Error; err != nil {
			t.Fatal(err)
		}
		const period = report + "?inicio=2024-01-31&fim=2024-02-01&q=RELATORIO"
		for _, url := range []string{period, period + "&pagina=2"} {
			body := get(url)
			if !strings.Contains(body, "R$ 52,00 recebidos") || !strings.Contains(body, "R$ 2,00") {
				t.Fatal("total ou agrupamento incorreto", url)
			}
		}
		if !strings.Contains(get(report+"?inicio=&fim=&q=relatorio1%40"), "R$ 3,00 recebidos") {
			t.Fatal("histórico por cliente incorreto")
		}
	})
	e = server("")
	request(operatorSession, "/admin", nil, 404)
}
