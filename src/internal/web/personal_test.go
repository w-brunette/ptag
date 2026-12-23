package web

import (
	"bytes"
	"context"
	"errors"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/skip2/go-qrcode"
	"github.com/w-brunette/ptag/src/internal/access"
	"github.com/w-brunette/ptag/src/tags"
)

func TestLabelSheet(t *testing.T) {
	png, err := qrcode.Encode("https://ptag.example/t/11111111-1111-4111-8111-111111111111", qrcode.Medium, 768)
	if err != nil {
		t.Fatal(err)
	}
	data, err := labelSheet(png, "11111111-1111-4111-8111-111111111111")
	if err != nil || !bytes.HasPrefix(data, []byte("%PDF-")) || !bytes.Contains(data, []byte("/Subtype /Image")) || !bytes.Contains(data, []byte("/Count 1")) {
		t.Fatalf("PDF inválido: %v", err)
	}
}

func TestPersonalPostgres(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	const origin = "http://example.test"
	const id = "11111111-1111-4111-8111-111111111111"
	const base = "/minhas/" + id
	const public = "/t/" + id
	const email = "dono@example.org"
	svc := tags.New(db)
	var token string
	auth := access.Service{DB: db, Deliver: func(_ context.Context, _ string, code string) error { token = code; return nil }}
	login := func(addr string) string {
		if err := auth.Request(ctx, addr, ""); err != nil {
			t.Fatal(err)
		}
		session, _, err := auth.Confirm(ctx, token, "Cliente Teste")
		if err != nil {
			t.Fatal(err)
		}
		return session
	}
	owner := login(email)
	other := login("outra@example.org")
	sql := func(query string) {
		t.Helper()
		if err := db.Exec(query).Error; err != nil {
			t.Fatal(err)
		}
	}
	sql("INSERT INTO tags(public_id,customer_id,model,access_until) SELECT '" + id + "',id,'pet',now()+interval '1 day' FROM customers WHERE email='" + email + "'")
	sql("INSERT INTO tag_revisions(tag_id,number,description) SELECT id,1,'Megui' FROM tags")
	sql("UPDATE tags SET current_revision=1")
	e := echo.New()
	limitClock := time.Now()
	e.Use(security(origin, netip.Addr{}, func() time.Time { return limitClock }))
	Register(e, svc)
	Digital{Access: auth, Tags: svc, Origin: origin}.Register(e)
	call := func(session, path string, form url.Values, status int) string {
		t.Helper()
		method := "GET"
		if form != nil {
			method = "POST"
		}
		r := httptest.NewRequest(method, origin+path, strings.NewReader(form.Encode()))
		r.Header.Set("Origin", origin)
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		if session != "" {
			r.Header.Set("Cookie", "ptag_session="+session)
		}
		w := httptest.NewRecorder()
		e.ServeHTTP(w, r)
		if w.Code != status {
			t.Fatalf("%s %s = %d, esperado %d: %.200s", method, path, w.Code, status, w.Body.String())
		}
		return w.Body.String()
	}
	if !strings.HasPrefix(call(owner, base+"/etiquetas.pdf", nil, 200), "%PDF") {
		t.Fatal("PDF ausente")
	}
	call(other, base+"/etiquetas.pdf", nil, 404)
	lost := url.Values{"perdido": {"sim"}}
	call(owner, base+"/preferencias", lost, 404)
	if strings.Contains(call("", public, nil, 200), "leitura\" value") {
		t.Fatal("contato gratuito")
	}
	sql("UPDATE customers SET personal_until=now()+interval '1 year'")
	if !strings.Contains(call(owner, "/minhas", nil, 200), "Plano Proteção") {
		t.Fatal("plano não exibido")
	}
	call(other, base+"/preferencias", lost, 404)
	call(owner, base+"/preferencias", lost, 303)
	read := func() string {
		body := call("", public, nil, 200)
		match := regexp.MustCompile(`name="leitura" value="([^"]+)"`).FindStringSubmatch(body)
		if len(match) != 2 || !strings.Contains(body, "Modo perdido") || strings.Contains(body, email) || strings.Contains(body, "recado secreto") {
			t.Fatal("perfil público incorreto")
		}
		return match[1]
	}
	form := url.Values{"leitura": {read()}, "mensagem": {"recado secreto <script>"}, "compartilhar": {"sim"}, "latitude": {"NaN"}, "longitude": {"-46.1"}}
	call("", public+"/mensagem", form, 400)
	form.Set("latitude", "-23.5")
	call("", public+"/mensagem", form, 200)
	call("", public+"/mensagem", form, 409)
	inbox := call(owner, base, nil, 200)
	for _, tab := range []string{"qr", "atividade", "mensagens", "historico", "preferencias"} {
		if !strings.Contains(inbox, `href="#`+tab+`"`) || strings.Count(inbox, `id="`+tab+`"`) != 1 {
			t.Fatal("aba sem destino único", tab)
		}
	}
	if !strings.Contains(inbox, "/static/tag-tabs.js") {
		t.Fatal("navegação por abas ausente")
	}
	if !strings.Contains(inbox, "recado secreto &lt;script&gt;") || !strings.Contains(inbox, "-23.50000") {
		t.Fatal(inbox)
	}
	os.WriteFile("/private/tmp/ptag-tabs.4ml2rSE0/index.html", []byte(strings.NewReplacer("/static/", "", base+"/qr.png", "qr.png").Replace(inbox)), 0600)
	os.WriteFile("/private/tmp/ptag-tabs.4ml2rSE0/qr.png", []byte(call(owner, base+"/qr.png", nil, 200)), 0600)
	call(other, base, nil, 404)
	form.Set("leitura", read())
	form.Del("compartilhar")
	call("", public+"/mensagem", form, 200)
	for _, path := range []string{"/minhas", base} {
		html := call(owner, path, nil, 200)
		if !strings.Contains(html, "openstreetmap.org/#map=11/-23.5/-46.1") || !strings.Contains(html, "Sem localização · ") {
			t.Fatal("região ausente", path)
		}
	}
	if strings.Contains(call(other, "/minhas", nil, 200), "-23.5") {
		t.Fatal("localização de outro cliente")
	}
	var located int
	if err := db.Raw("SELECT count(*) FROM tag_messages WHERE latitude IS NOT NULL").Scan(&located).Error; err != nil || located != 1 {
		t.Fatal("localização sem consentimento", err)
	}
	form.Set("leitura", read())
	sql("UPDATE tags SET paused=true")
	call("", public+"/mensagem", form, 410)
	sql("UPDATE tags SET paused=false")
	alerts := access.Alerts{DB: db, Origin: origin, Send: func(context.Context, string, string, string) error {
		return errors.New("simulação de indisponibilidade")
	}}
	if _, err := alerts.Next(ctx); err == nil {
		t.Fatal("esperava falha de entrega")
	}
	sql("UPDATE tag_notifications SET next_attempt=now()")
	var sent int
	alerts.Send = func(_ context.Context, to, subject, body string) error {
		if to != email || !strings.Contains(body, origin+base) || strings.Contains(body, "recado secreto") || strings.Contains(body, "-23.5") {
			t.Fatal("aviso inválido")
		}
		sent++
		return nil
	}
	for i := 0; i < 3; i++ {
		if _, err := alerts.Next(ctx); err != nil {
			t.Fatal(err)
		}
	}
	if sent != 2 {
		t.Fatalf("%d avisos, esperava 2", sent)
	}
	if !strings.Contains(call(owner, base, nil, 200), "10 de 12") {
		t.Fatal("saldo de mensagens incorreto")
	}
	for i := 0; i < 10; i++ {
		if err := svc.Manager.Contact(ctx, id, read(), "outra mensagem", nil, nil); err != nil {
			t.Fatal(err)
		}
	}
	if strings.Contains(call("", public, nil, 200), `name="leitura"`) {
		t.Fatal("formulário após fim da cota")
	}
	if err := svc.Manager.Contact(ctx, id, form.Get("leitura"), "excedente", nil, nil); !errors.Is(err, tags.ErrUnavailable) {
		t.Fatal("cota excedida", err)
	}
	sql("UPDATE tag_messages SET sent_at=now()-interval '1 month'")
	if !strings.Contains(call(owner, base, nil, 200), "12 de 12") {
		t.Fatal("renovação da cota")
	}
	// Leave an unused reading and an undelivered alert from the paid period.
	form.Set("leitura", read())
	form.Set("compartilhar", "sim")
	sql("INSERT INTO tag_notifications(tag_id,kind) SELECT id,'read' FROM tags")
	sql("UPDATE customers SET personal_until=now()")
	// Reset the request window so the expired plan, not the rate limit, blocks the stale form.
	limitClock = limitClock.Add(time.Minute)
	profile := call("", public, nil, 200)
	if !strings.Contains(profile, "Megui") || strings.Contains(profile, "Modo perdido") || strings.Contains(profile, `name="leitura"`) {
		t.Fatal("perfil público incorreto após vencimento")
	}
	expired := call(owner, base, nil, 200)
	for _, hidden := range []string{"recado secreto", "-23.50000", `id="mensagens"`, `name="perdido"`, `name="alertas"`, `name="mensagens"`} {
		if strings.Contains(expired, hidden) {
			t.Fatalf("recurso pago ainda disponível: %s", hidden)
		}
	}
	call(owner, base+"/revisoes/1", nil, 404)
	if strings.Contains(expired, `id="historico"`) || strings.Contains(expired, "Ver revisão") || !strings.Contains(expired, "Renovar plano") {
		t.Fatal("histórico exposto ou renovação indisponível")
	}
	ownerID, err := auth.Owner(ctx, owner)
	if err != nil {
		t.Fatal(err)
	}
	details, err := svc.Manager.Details(ctx, ownerID, id)
	if err != nil || details.Plan.Active || details.Lost || details.NotifyReads || details.AllowMessages || len(details.Messages) != 0 || len(details.History) != 0 {
		t.Fatal("dados pagos disponíveis no servidor após o vencimento", err)
	}
	call(owner, base+"/preferencias", lost, 404)
	call("", public+"/mensagem", form, 410)
	if ok, err := alerts.Next(ctx); err != nil || ok || sent != 2 {
		t.Fatal("alerta enviado com plano vencido", err)
	}
	call(owner, base+"/etiquetas.pdf", nil, 200)
	sql("UPDATE customers SET personal_until=now()+interval '1 month'")
	restored := call(owner, base, nil, 200)
	call(owner, base+"/revisoes/1", nil, 200)
	if !strings.Contains(restored, "Ver revisão 1") || !strings.Contains(restored, "recado secreto") || !strings.Contains(restored, "-23.50000") || !strings.Contains(restored, "12 de 12") {
		t.Fatal("renovação não restaurou o acesso aos dados preservados")
	}
	read()
}
