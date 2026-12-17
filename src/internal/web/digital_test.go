package web

import (
	"bytes"
	"image"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/w-brunette/ptag/src/internal/access"
	"github.com/w-brunette/ptag/src/internal/tags"
)

func TestDigitalPostgres(t *testing.T) {
	tx := testDB(t)
	var code string
	delivery := func(email, token string) error { code = token; return nil }
	e := echo.New()
	svc := tags.New(tx)
	Register(e, svc)
	const origin = "http://example.test"
	Digital{Access: access.Service{DB: tx, Deliver: delivery}, Tags: svc, Origin: origin}.Register(e)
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
		post("/acesso", "email="+url.QueryEscape(email)+"&modelo="+model, 200)
		if code == "" {
			t.Fatal("sem link")
		}
		get("/confirmar?codigo="+code, 200)
		w := post("/confirmar", "codigo="+code, 303)
		cookie = w.Result().Cookies()[0]
		return w.Header().Get("Location")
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
	first := get(public, 200)
	if !strings.Contains(first, "Megui") || !strings.Contains(first, "data:image/png") || strings.Contains(first, "segredo") {
		t.Fatal(first)
	}
	save("1", "Segunda", 204)
	save("2", "Segunda", 204)
	if !strings.Contains(get(public, 200), "Segunda") {
		t.Fatal("revisão atual")
	}
	if snap := get(base+"/revisoes/1", 200); !strings.Contains(snap, "Primeira") || strings.Contains(snap, "segredo") {
		t.Fatal(snap)
	}
	if s := get(base, 200); !strings.Contains(s, "Ver revisão 1") || !strings.Contains(s, "Ver revisão 2") || strings.Contains(s, "Revisão 3") {
		t.Fatal(s)
	}
	if get(base+"/qr.png", 200) != qr {
		t.Fatal("QR mudou")
	}
	post(base+"/pausa", "pausa=sim", 303)
	get(public, 404)
	post(base+"/pausa", "pausa=nao", 303)
	list := get("/minhas", 200)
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
	save("2", "Alheia", 404)
	if login("teste@example.org", "") != "/minhas" {
		t.Fatal("recuperação")
	}
	if s := get("/minhas", 200); strings.Count(s, base) != 1 || strings.Count(s, second) != 1 || !strings.Contains(s, "Furadeira") || !strings.Contains(s, "Segunda") || strings.Count(s, `class="choice"`) != 2 {
		t.Fatal(s)
	}
	get(base, 200)
}
