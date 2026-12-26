package web

import (
	"context"
	"errors"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/w-brunette/ptag/src/internal/access"
	"github.com/w-brunette/ptag/src/internal/admin"
	"github.com/w-brunette/ptag/src/internal/documents"
	"github.com/w-brunette/ptag/src/internal/web/views"
	"github.com/w-brunette/ptag/src/tags"
)

func TestLoansPostgres(t *testing.T) {
	db := testPool(t)
	ctx := context.Background()
	const origin = "http://example.test"
	var code string
	auth := access.New(db, "", func(_ context.Context, email, token string) error { code = token; return nil })
	login := func(email, model string) (string, string) {
		if err := auth.Request(ctx, email, model); err != nil {
			t.Fatal(err)
		}
		token, id, err := auth.Confirm(ctx, code, "Cliente Teste")
		if err != nil {
			t.Fatal(err)
		}
		return token, id
	}
	session, id := login("titular@example.org", "produto")
	other, pet := login("outro@example.org", "pet")
	actor, err := auth.Owner(ctx, session)
	if err != nil {
		t.Fatal(err)
	}
	svc := tags.New(db)
	e := echo.New()
	e.Use(Security(origin, netip.Addr{}))
	Register(e, svc)
	Digital{Documents: documents.Renderer{}, Access: auth, Admin: admin.New(db, ""), Tags: svc, Origin: origin}.Register(e)
	path := "/minhas/" + id + "/retiradas"
	public := "/t/" + id
	call := func(token, path string, form url.Values, want int) *httptest.ResponseRecorder {
		t.Helper()
		method := "GET"
		if form != nil {
			method = "POST"
		}
		req := httptest.NewRequest(method, origin+path, strings.NewReader(form.Encode()))
		req.Header.Set("Origin", origin)
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		if token != "" {
			req.Header.Set("Cookie", "ptag_session="+token)
		}
		w := httptest.NewRecorder()
		e.ServeHTTP(w, req)
		if w.Code != want {
			t.Fatalf("%s %s: %d, esperado %d: %.300s", method, path, w.Code, want, w.Body.String())
		}
		return w
	}
	toggle := url.Values{"acao": {"ativar"}}
	setPlan := func(active bool) {
		t.Helper()
		if err := db.Exec("UPDATE customers SET personal_until=CASE WHEN ? THEN now()+interval '1 month' ELSE now() END WHERE id=?", active, actor).Error; err != nil {
			t.Fatal(err)
		}
	}
	call(session, path, nil, 404)
	call(session, path, toggle, 404)
	if w := call(session, "/minhas?aba=retiradas", nil, 303); w.Header().Get("Location") != "/minhas/assinatura" {
		t.Fatal("aba gratuita não direcionou para a assinatura")
	}
	if html := call(session, "/minhas/tags", nil, 200).Body.String(); strings.Contains(html, path) || !strings.Contains(html, `Retiradas e devoluções<svg class="paid-lock"`) {
		t.Fatal("atalho de retirada gratuito sem bloqueio")
	}
	setPlan(true)
	call(other, path, nil, 404)
	call(other, path, toggle, 404)
	call(other, "/minhas/"+pet+"/retiradas", toggle, 404)
	call(session, path, toggle, 303)
	take := url.Values{"acao": {"retirar"}, "versao": {"0"}, "responsavel": {"Ana Silva"}, "destino": {"Obra Alfa"}}
	call(session, path, take, 409)
	if err := db.Exec(`INSERT INTO tag_revisions(tag_id,number,description) SELECT id,1,'Furadeira' FROM tags WHERE public_id=?`, id).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("UPDATE tags SET current_revision=1,access_until=now()+interval '1 year' WHERE public_id=?", id).Error; err != nil {
		t.Fatal(err)
	}
	w := call("", path, nil, 303)
	if w.Header().Get("Location") != "/entrar" || len(w.Result().Cookies()) != 1 || w.Result().Cookies()[0].Value != id {
		t.Fatal("login pelo QR")
	}
	if err := auth.Request(ctx, "titular@example.org", ""); err != nil {
		t.Fatal(err)
	}
	confirm := httptest.NewRequest("POST", origin+"/confirmar", strings.NewReader("codigo="+code))
	confirm.Header.Set("Origin", origin)
	confirm.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	confirm.AddCookie(w.Result().Cookies()[0])
	logged := httptest.NewRecorder()
	e.ServeHTTP(logged, confirm)
	if logged.Code != 303 || logged.Header().Get("Location") != path {
		t.Fatal("não voltou ao item após confirmar o login")
	}
	if !strings.Contains(call(session, path, nil, 200).Body.String(), "Registrar retirada") {
		t.Fatal("formulário ausente")
	}
	take.Set("prazo", "2000-01-01")
	call(session, path, take, 422)
	take.Set("prazo", "2099-01-01")
	take.Set("responsavel", "  ")
	call(session, path, take, 422)
	take.Set("responsavel", "Ana Silva")
	call(other, path, take, 404)
	call(session, path, take, 303)
	call(session, path, take, 409)
	call(session, path, url.Values{"acao": {"desativar"}}, 409)
	visible := call("", public, nil, 200).Body.String()
	if !strings.Contains(visible, path) || strings.Contains(visible, "Ana Silva") || strings.Contains(visible, "Obra Alfa") {
		t.Fatal("dados privados no QR ou atalho ausente")
	}
	if err := db.Exec("UPDATE tag_loans SET due_on=current_date-2").Error; err != nil {
		t.Fatal(err)
	}
	if body := call(session, "/minhas", nil, 200).Body.String(); !strings.Contains(body, "Em atraso há 2 dias") || !strings.Contains(body, "Destino: Obra Alfa") || !strings.Contains(body, "Devolução prevista para") || !strings.Contains(body, "Retirada em") {
		t.Fatal("resumo da retirada incompleto")
	}
	if body := call(session, "/minhas?aba=retiradas", nil, 200).Body.String(); !strings.Contains(body, "Em atraso · Com Ana Silva") || !strings.Contains(body, "1 em atraso") {
		t.Fatal("retirada ausente na aba Retiradas")
	}
	if !strings.Contains(call(session, "/minhas/tags", nil, 200).Body.String(), "Em atraso · Com Ana Silva") {
		t.Fatal("atraso ausente")
	}
	if !strings.Contains(call(session, path, nil, 200).Body.String(), "Obra Alfa") {
		t.Fatal("destino ausente")
	}
	ledger, err := svc.Ledger(ctx, actor, id)
	if err != nil || ledger.Current == nil {
		t.Fatal("retirada ausente", err)
	}
	ret := url.Values{"acao": {"devolver"}, "versao": {strconv.FormatInt(ledger.LastID, 10)}}
	setPlan(false)
	call(session, path, nil, 404)
	call(session, path, ret, 404)
	call(session, path, take, 404)
	call(session, path, url.Values{"acao": {"desativar"}}, 404)
	if html := call("", public, nil, 200).Body.String(); strings.Contains(html, path) || !strings.Contains(html, "Furadeira") {
		t.Fatal("atalho público ou consulta incorreta após vencimento")
	}
	if html := call(session, "/minhas/tags", nil, 200).Body.String(); strings.Contains(html, "Ana Silva") || strings.Contains(html, path) {
		t.Fatal("dados de retirada expostos após vencimento")
	}
	items, err := svc.List(ctx, actor)
	if err != nil || len(items) != 1 || items[0].Borrower != "" || items[0].LoansEnabled || items[0].Overdue {
		t.Fatal("retirada exposta na listagem", err)
	}
	setPlan(true)
	if html := call(session, path, nil, 200).Body.String(); !strings.Contains(html, "Ana Silva") {
		t.Fatal("retirada perdida após renovação")
	}
	call(other, path, ret, 404)
	if err := svc.Pause(ctx, actor, id, true); err != nil {
		t.Fatal(err)
	}
	call(session, path, ret, 303)
	call(session, path, ret, 409)
	for _, url := range []string{"/minhas", "/minhas/" + id} {
		html := call(session, url, nil, 200).Body.String()
		if !strings.Contains(html, "Retiradas <strong>1") || !strings.Contains(html, "Devoluções <strong>1") || !strings.Contains(html, "Ana Silva") {
			t.Fatal("movimentações ausentes", url)
		}
	}
	if !strings.Contains(call(session, path, nil, 200).Body.String(), "Devolução em") {
		t.Fatal("histórico ausente")
	}
	if err := svc.Pause(ctx, actor, id, false); err != nil {
		t.Fatal(err)
	}
	call(session, path, take, 409)
	start := make(chan struct{})
	results := make(chan error, 2)
	for _, name := range []string{"Bia", "Carlos"} {
		go func() {
			<-start
			results <- svc.Move(ctx, actor, id, tags.Movement{Action: "retirar", Borrower: name, LastID: ledger.LastID})
		}()
	}
	close(start)
	var success, conflict int
	for range 2 {
		err := <-results
		switch {
		case err == nil:
			success++
		case errors.Is(err, tags.ErrConflict):
			conflict++
		default:
			t.Fatal(err)
		}
	}
	if success != 1 || conflict != 1 {
		t.Fatalf("sucesso %d conflitos %d", success, conflict)
	}
	call(session, path, ret, 409)
	latest, err := svc.Ledger(ctx, actor, id)
	if err != nil || latest.Current == nil || len(latest.History) != 1 {
		t.Fatal("histórico inconsistente", err)
	}
	ret.Set("versao", strconv.FormatInt(latest.LastID, 10))
	call(session, path, ret, 303)
	call(session, path, url.Values{"acao": {"desativar"}}, 303)
	if strings.Contains(call("", public, nil, 200).Body.String(), path) || !strings.Contains(call(session, path, nil, 200).Body.String(), "Ana Silva") {
		t.Fatal("desativação incorreta")
	}
}

func TestLoanOverview(t *testing.T) {
	items := []tags.Item{
		{Model: "pet"},
		{Model: "outro", LoansEnabled: true},
		{Model: "produto", Borrower: "João", LoansEnabled: true},
		{Model: "produto", Borrower: "Ana", LoansEnabled: true, Overdue: true},
	}
	summary := views.SummarizeLoans(items)
	if len(summary.Loans) != 3 || summary.Borrowed != 2 || summary.Overdue != 1 || summary.Loans[0].Borrower != "Ana" || summary.Loans[1].Borrower != "João" || items[0].Model != "pet" {
		t.Fatal(summary)
	}
}
