package web

import (
	"bytes"
	"context"
	"image"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/w-brunette/ptag/src/internal/access"
	"github.com/w-brunette/ptag/src/internal/admin"
	"github.com/w-brunette/ptag/src/internal/documents"
	"github.com/w-brunette/ptag/src/tags"
)

func TestDigitalPostgres(t *testing.T) {
	tx := testDB(t)
	var code string
	delivery := func(_ context.Context, email, token string) error { code = token; return nil }
	e := echo.New()
	svc := tags.New(tx)
	Register(e, svc)
	const origin = "http://example.test"
	e.Use(Security(origin, netip.Addr{}))
	Digital{Documents: documents.Renderer{}, Access: access.New(tx, "", delivery), Admin: admin.New(tx, ""), Tags: svc, Origin: origin}.Register(e)
	var cookie *http.Cookie
	call := func(method, path string, data io.Reader, kind string, status int) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, origin+path, data)
		req.Header.Set("Origin", origin)
		req.Header.Set("Content-Type", kind)
		if cookie != nil {
			req.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		e.ServeHTTP(w, req)
		if w.Code != status {
			t.Fatalf("%s %s: got %d, expected %d: %.250s", method, path, w.Code, status, w.Body.String())
		}
		return w
	}
	get := func(path string, status int) string {
		t.Helper()
		return call("GET", path, nil, "", status).Body.String()
	}
	post := func(path, form string, status int) *httptest.ResponseRecorder {
		t.Helper()
		return call("POST", path, strings.NewReader(form), "application/x-www-form-urlencoded", status)
	}
	login := func(email, model string) string {
		t.Helper()
		code = ""
		endpoint := "/acesso"
		if model == "" {
			endpoint = "/entrar"
		}
		post(endpoint, "email="+url.QueryEscape(email)+"&modelo="+model, 200)
		if code == "" {
			t.Fatal("sem link")
		}
		get("/confirmar?codigo="+code, 200)
		w := post("/confirmar", "codigo="+code+"&nome=Cliente", 303)
		cookie = w.Result().Cookies()[0]
		return w.Header().Get("Location")
	}
	if !strings.Contains(get("/", 200), `href="/entrar">Entrar ou criar conta`) || !strings.Contains(get("/entrar", 200), `action="/entrar"`) {
		t.Fatal("entrada ausente")
	}
	firstResponse := post("/entrar", "email=novo@example.org&modelo=pet", 200).Body.String()
	if code == "" || !strings.Contains(firstResponse, "Confira seu e-mail") {
		t.Fatal("primeiro acesso sem link")
	}
	if body := get("/confirmar?codigo="+code, 200); !strings.Contains(body, `name="nome"`) || strings.Contains(body, "login.js") {
		t.Fatal("primeiro acesso deve solicitar nome")
	}
	if body := post("/confirmar", "codigo="+code+"&nome=+++", 200).Body.String(); !strings.Contains(body, "Informe seu nome") {
		t.Fatal("nome vazio aceito")
	}
	var count int
	if err := tx.Raw("SELECT count(*) FROM customers WHERE email='novo@example.org'").Scan(&count).Error; err != nil || count != 0 {
		t.Fatalf("conta criada antes da confirmação: %d, %v", count, err)
	}
	confirmed := post("/confirmar", "codigo="+code+"&nome=Ana++Maria", 303)
	if confirmed.Header().Get("Location") != "/minhas" {
		t.Fatal("login não deve emitir tag")
	}
	cookie = confirmed.Result().Cookies()[0]
	if body := get("/minhas", 200); !strings.Contains(body, `href="/minhas/tags">Criar minha primeira tag`) || strings.Contains(body, "/minhas/nova") {
		t.Fatal("atalho da primeira tag ausente")
	}
	if body := get("/minhas/tags", 200); !strings.Contains(body, "Criar minha primeira tag") || !strings.Contains(body, `<details class="panel" open>`) {
		t.Fatal("primeira emissão indisponível")
	}
	post("/sair", "", 303)
	post("/entrar", "email=novo@example.org", 200)
	for i := 0; i < 2; i++ {
		body := get("/confirmar?codigo="+code, 200)
		if !strings.Contains(body, "/static/login.js") || strings.Contains(body, `name="nome"`) {
			t.Fatal("link existente não iniciou login automático")
		}
	}
	returning := post("/confirmar", "codigo="+code, 303)
	cookie = returning.Result().Cookies()[0]
	if !strings.Contains(get("/minhas", 200), "Olá, Ana Maria") || !strings.Contains(get("/", 200), "Olá, Ana Maria") {
		t.Fatal("nome ausente")
	}
	if strings.Contains(get("/confirmar?codigo="+code, 200), "login.js") {
		t.Fatal("reutilização do link")
	}
	if err := tx.Exec("UPDATE customers SET display_name=NULL WHERE email='novo@example.org'").Error; err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(get("/minhas", 200), `action="/minhas/nome"`) {
		t.Fatal("cadastro antigo sem opção de informar nome")
	}
	post("/minhas/nome", "nome=Ana+Silva", 303)
	post("/minhas/nome", "nome=Outro", 303)
	if !strings.Contains(get("/minhas", 200), "Olá, Ana Silva") {
		t.Fatal("nome legado não preservado")
	}
	if returning.Header().Get("Location") != "/minhas" {
		t.Fatal("conta sem tags não conseguiu entrar")
	}
	post("/sair", "", 303)
	if err := tx.Exec(`INSERT INTO access_links(digest,email)
 SELECT uuid_send(gen_random_uuid()), 'limite@example.org' FROM generate_series(1,5)`).Error; err != nil {
		t.Fatal(err)
	}
	code = ""
	if body := post("/acesso", "email=limite@example.org&modelo=pet", 429).Body.String(); code != "" || !strings.Contains(body, "Limite de solicitações") {
		t.Fatal("limite de envio")
	}

	path := login("teste@example.org", "pet")
	if !strings.HasSuffix(path, "/editar") {
		t.Fatal(path)
	}
	post("/confirmar", "codigo="+code, 200)
	base := strings.TrimSuffix(path, "/editar")
	public := "/t/" + strings.TrimPrefix(base, "/minhas/")
	get(path, 200)
	get(public, 404)
	qr := get(base+"/qr.png?download=1", 200)
	if _, err := png.Decode(strings.NewReader(qr)); err != nil {
		t.Fatal(err)
	}
	save := func(version, desc string, status int) {
		t.Helper()
		var b bytes.Buffer
		writer := multipart.NewWriter(&b)
		writer.WriteField("description", desc)
		writer.WriteField("revision", version)
		writer.WriteField("keep", "true")
		writer.WriteField("fields", `[{"Kind":"text","Label":"Nome","Value":"Megui","Public":true},{"Kind":"text","Label":"Interno","Value":"segredo"}]`)
		if version == "0" {
			file, _ := writer.CreateFormFile("photo", "tag.png")
			if err := png.Encode(file, image.NewRGBA(image.Rect(0, 0, 4, 4))); err != nil {
				t.Fatal(err)
			}
		}
		writer.Close()
		call("POST", path, &b, writer.FormDataContentType(), status)
	}
	save("0", "Primeira", 204)
	save("0", "Repetida", 409)
	if !strings.Contains(get(path, 200), "segredo") {
		t.Fatal("campos privados ausentes no editor")
	}
	if !strings.Contains(get("/minhas/tags", 200), `src="`+base+`/foto"`) {
		t.Fatal("miniatura ausente no cartão")
	}
	if _, err := png.Decode(strings.NewReader(get(base+"/foto", 200))); err != nil {
		t.Fatal(err)
	}
	first := get(public, 200)
	if !strings.Contains(first, "Megui") || !strings.Contains(first, "data:image/png") || strings.Contains(first, "segredo") {
		t.Fatal(first)
	}
	save("1", "Segunda", 204)
	save("2", "Segunda", 204)
	var stored int
	if err := tx.Raw(`SELECT count(*) FROM tag_revisions WHERE photo IS NOT NULL AND thumbnail IS NOT NULL`).Scan(&stored).Error; err != nil || stored != 1 {
		t.Fatal("cópias da foto", stored, err)
	}
	if _, err := png.Decode(strings.NewReader(get(base+"/foto", 200))); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(get(public, 200), "Segunda") {
		t.Fatal("revisão atual")
	}
	get(base+"/revisoes/1", 404)
	if body := get(base, 200); strings.Contains(body, `id="historico"`) || strings.Contains(body, "Ver revisão") {
		t.Fatal("histórico liberado no gratuito")
	}
	if list := get("/minhas/tags", 200); strings.Contains(list, "#historico") || !strings.Contains(list, `Histórico<svg class="paid-lock"`) {
		t.Fatal("atalho de histórico sem bloqueio")
	}
	if err := tx.Exec("UPDATE customers SET personal_until=now()+interval '1 month' WHERE email='teste@example.org'").Error; err != nil {
		t.Fatal(err)
	}
	if snap := get(base+"/revisoes/1", 200); !strings.Contains(snap, "Primeira") || strings.Contains(snap, "segredo") {
		t.Fatal(snap)
	}
	if body := get(base, 200); !strings.Contains(body, `href="#revisoes"`) || !strings.Contains(body, base+"/revisoes/1") || !strings.Contains(body, base+"/revisoes/2") || strings.Contains(body, "segredo") {
		t.Fatal("histórico de publicações sem leituras incorreto")
	}
	if s := get(base, 200); !strings.Contains(s, "Nenhuma leitura até agora.") {
		t.Fatal("leituras gratuitas apareceram após a ativação")
	}
	get(public, 200)
	if s := get(base, 200); strings.Count(s, "Ver revisão 2") != 1 || strings.Contains(s, "Ver revisão 1") {
		t.Fatal("histórico após a ativação incorreto")
	}
	if get(base+"/qr.png", 200) != qr {
		t.Fatal("QR mudou")
	}
	post(base+"/pausa", "pausa=sim", 303)
	get(public, 404)
	post(base+"/pausa", "pausa=nao", 303)
	list := get("/minhas/tags", 200)
	match := regexp.MustCompile(`name="pedido" value="([^"]+)"`).FindStringSubmatch(list)
	if len(match) != 2 {
		t.Fatal("formulário de emissão ausente")
	}
	form := "modelo=produto&pedido=" + match[1]
	secondPath := post("/minhas/nova", form, 303).Header().Get("Location")
	second := strings.TrimSuffix(secondPath, "/editar")
	if second == base || secondPath != post("/minhas/nova", form, 303).Header().Get("Location") {
		t.Fatal("emissão duplicada")
	}
	if !strings.Contains(get(secondPath, 200), `data-model="produto"`) {
		t.Fatal("modelo incorreto")
	}
	if get(second+"/qr.png", 200) == qr {
		t.Fatal("QR repetido")
	}
	if strings.Contains(get(second, 200), "Ver revisão") {
		t.Fatal("histórico compartilhado")
	}
	path = secondPath
	save("0", "Furadeira", 204)
	path = base + "/editar"
	post(second+"/pausa", "pausa=sim", 303)
	get(public, 200)
	post("/sair", "", 303)
	post("/minhas/nova", form, 303)
	get(base, 303)
	login("outro@example.org", "produto")
	get(second, 404)
	get(base, 404)
	get(path, 404)
	get(base+"/qr.png", 404)
	get(base+"/foto", 404)
	save("2", "Alheia", 404)
	post("/sair", "", 303)
	code = ""
	if body := post("/entrar", "email=teste@example.org", 200).Body.String(); body != firstResponse || code == "" {
		t.Fatal("login cadastrado deve enviar link")
	}
	if err := tx.Exec("UPDATE access_links SET expires_at=now() WHERE used_at IS NULL").Error; err != nil {
		t.Fatal(err)
	}
	post("/confirmar", "codigo="+code, 200)
	get("/minhas", 303)
	if login("TESTE@example.org", "") != "/minhas" {
		t.Fatal("recuperação")
	}
	if w := call("GET", "/entrar", nil, "", 303); w.Header().Get("Location") != "/minhas" {
		t.Fatal("sessão não reconhecida")
	}
	dashboard := get("/minhas", 200)
	if !strings.Contains(dashboard, `href="/minhas/tags?situacao=paused"`) || !strings.Contains(dashboard, "Atividade das tags") || strings.Contains(dashboard, `class="tag-grid"`) {
		t.Fatal("visão geral incorreta")
	}
	list = get("/minhas/tags?situacao=paused", 200)
	if !strings.Contains(list, `value="paused" selected`) || strings.Contains(list, "Atividade das tags") || strings.Contains(list, "tag-metrics") {
		t.Fatal("filtro ou separação das páginas incorreta")
	}
	if strings.Count(list, `class="tag-actions"`) != 2 || !strings.Contains(list, "Furadeira") || !strings.Contains(list, "Segunda") {
		t.Fatal(list)
	}
	for _, tag := range []string{base, second} {
		for _, suffix := range []string{"#historico", "/editar"} {
			if !strings.Contains(list, `href="`+tag+suffix+`"`) {
				t.Fatal("atalho ausente", tag, suffix)
			}
		}
		get(tag+"/editar", 200)
		get(tag, 200)
	}
	save("2", "Após login", 204)
	if !strings.Contains(get(base, 200), "Ver revisão 2") || !strings.Contains(get(public, 200), "Após login") {
		t.Fatal("histórico ou edição após login")
	}
	// Both tags have 51 reads this month, plus one earlier month on the first tag.
	if err := tx.Exec(`UPDATE tag_readings SET read_at=now()-interval '40 days';
 INSERT INTO tag_readings(tag_id,revision,read_at)
 SELECT t.id,1,date_trunc('month',now(),'UTC') FROM tags t
 JOIN customers c ON t.customer_id=c.id WHERE c.email='teste@example.org';
 INSERT INTO tag_readings(tag_id,revision,read_at)
 SELECT t.id,t.current_revision,now() FROM tags t JOIN customers c ON t.customer_id=c.id
 CROSS JOIN generate_series(1,50) WHERE c.email='teste@example.org'`).Error; err != nil {
		t.Fatal(err)
	}
	if html := get(second, 200); strings.Count(html, "Ver revisão") != 50 || !strings.Contains(html, "Até 50 leituras por mês") {
		t.Fatal("limite mensal da segunda tag")
	}
	if html := get(base, 200); strings.Count(html, "Ver revisão 3") != 51 || strings.Contains(html, "Ver revisão 1") || !strings.Contains(html, "Ver revisão 2") {
		t.Fatal("leituras antigas do mês ou histórico anterior incorreto")
	}
	if !strings.Contains(get(public, 200), "Após login") {
		t.Fatal("limite de histórico bloqueou o perfil")
	}
	if html := get("/minhas", 200); !strings.Contains(html, "Leituras <strong>100</strong>") {
		t.Fatal("limite de leituras por tag no painel")
	}
	if err := tx.Exec("UPDATE customer_sessions SET expires_at=now()").Error; err != nil {
		t.Fatal(err)
	}
	get("/minhas", 303)
	get(path, 303)
}
