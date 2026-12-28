package web

import (
	"fmt"
	"html"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/w-brunette/ptag/src/internal/web/views"
	"github.com/w-brunette/ptag/src/tags"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestTagModelChoices(t *testing.T) {
	renderTemplate := func(name string, data any) string {
		t.Helper()
		var body strings.Builder
		if err := pages.fragments.ExecuteTemplate(&body, name, data); err != nil {
			t.Fatal(err)
		}
		return body.String()
	}
	home := renderTemplate("public/journey", views.Home{Step: 1})
	account := renderTemplate("tags/list", views.TagList{})
	for _, model := range views.TagModels {
		link := `href="/?modelo=` + model.ID + `"`
		option := `<option value="` + model.ID + `">` + model.Label + "</option>"
		var found bool
		_, home, found = strings.Cut(home, link)
		card, _, _ := strings.Cut(home, "</a>")
		if !found || !strings.Contains(card, "<strong>"+model.Label+"</strong>") {
			t.Errorf("Opção incorreta na página inicial para %s", model.ID)
		}
		_, account, found = strings.Cut(account, option)
		if !found {
			t.Errorf("Opção ausente ou fora de ordem em Minhas tags: %s", option)
		}
		if label := renderTemplate("components/model", views.Home{Model: model.ID}); label != model.Label {
			t.Errorf("Perfil %s exibido como %q", model.ID, label)
		}
	}
}

func TestExamples(t *testing.T) {
	e := echo.New()
	Register(e, tags.Service{})
	for _, partial := range []bool{true, false} {
		req := httptest.NewRequest("GET", "/?modelo=produto", nil)
		if partial {
			req.Header.Set("HX-Request", "true")
		}
		w := httptest.NewRecorder()
		e.ServeHTTP(w, req)
		body := w.Body.String()
		if w.Code != 200 || !strings.Contains(body, "Furadeira") || strings.Contains(body, "<main>") == partial {
			t.Fatal(body)
		}
	}
}

func testPool(t *testing.T) *gorm.DB {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("defina TEST_DATABASE_URL para testar com PostgreSQL")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	pool, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pool.Close() })
	u, err := url.Parse(dsn)
	if err != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") {
		t.Fatal("TEST_DATABASE_URL deve ser uma URL PostgreSQL")
	}
	schema := fmt.Sprintf("ptag_test_%d", time.Now().UnixNano())
	if err := db.Exec("CREATE SCHEMA " + schema).Error; err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := db.Exec("DROP SCHEMA " + schema + " CASCADE").Error; err != nil {
			t.Error(err)
		}
	})
	query := u.Query()
	query.Set("search_path", schema)
	u.RawQuery = query.Encode()
	cmd := exec.Command("migrate", "-path", "../../../migrations", "-database", u.String(), "up")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("migrate up: %v: %s", err, out)
	}

	isolated, err := gorm.Open(postgres.Open(u.String()), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	conn, err := isolated.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	return isolated
}

func testDB(t *testing.T) *gorm.DB {
	tx := testPool(t).Begin()
	t.Cleanup(func() { tx.Rollback() })
	return tx
}

func TestPostgresReading(t *testing.T) {
	tx := testDB(t)
	runSQL := func(sql string) {
		t.Helper()
		if err := tx.Exec(sql).Error; err != nil {
			t.Fatal(err)
		}
	}
	runSQL(`INSERT INTO tags(public_id,access_until) VALUES ('0f657cd6-9757-486d-bb24-355630970abc',now()+interval '1 day')`)
	e := echo.New()
	Register(e, tags.New(tx))
	check := func(code int, want string) {
		t.Helper()
		w := httptest.NewRecorder()
		e.ServeHTTP(w, httptest.NewRequest("GET", "/t/0f657cd6-9757-486d-bb24-355630970abc", nil))
		body := w.Body.String()
		if w.Code != code || !strings.Contains(html.UnescapeString(body), want) || strings.Contains(body, "privado") || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("%d: %s", w.Code, body)
		}
	}
	check(404, "indisponível") // No owner.
	runSQL("INSERT INTO customers(email) VALUES ('history@example.org')")
	runSQL("UPDATE tags SET customer_id=(SELECT id FROM customers)")
	check(404, "indisponível") // Free.
	runSQL("UPDATE customers SET personal_until=now()+interval '1 month'")
	check(404, "indisponível")
	runSQL(`INSERT INTO tag_revisions(tag_id,number,description,fields)
 SELECT id,1,'Megui','[{"label":"Telefone","value":"+55 (11) 99999-1234","kind":"phone","public":true},{"label":"privado","value":"privado"}]' FROM tags`)
	runSQL("UPDATE tags SET current_revision=1")
	check(200, "tel:+5511999991234")
	runSQL("INSERT INTO tag_revisions(tag_id,number,description) SELECT id,2,'Novo perfil' FROM tags")
	runSQL("UPDATE tags SET current_revision=2")
	check(200, "Novo perfil")
	runSQL("UPDATE customers SET personal_until=now()")
	check(200, "Novo perfil") // Paid plan expired.
	runSQL("UPDATE customers SET trial_requested_at=now()")
	check(200, "Novo perfil") // Legacy request.
	runSQL("UPDATE customers SET personal_until=now()+interval '7 days',trial_until=now()+interval '7 days'")
	check(200, "Novo perfil") // Active trial.
	runSQL("UPDATE customers SET personal_until=now(),trial_until=now()")
	check(200, "Novo perfil") // Expired trial.
	runSQL("UPDATE tags SET paused=true")
	check(404, "indisponível")
	runSQL("UPDATE customers SET personal_until=now()+interval '1 month'")
	check(404, "indisponível")
	runSQL("UPDATE tags SET paused=false, access_until=now()")
	check(404, "indisponível")
	var results []string
	if err := tx.Raw("SELECT coalesce(revision::text,reason) FROM tag_readings ORDER BY read_at").Scan(&results).Error; err != nil {
		t.Fatal(err)
	}
	if strings.Join(results, ",") != "unpublished,1,2,2,paused,expired" {
		t.Fatal(results)
	}
}
func TestGuestSteps(t *testing.T) {
	e := echo.New()
	Register(e, tags.Service{})
	for _, partial := range []bool{false, true} {
		get := func(path string) string {
			t.Helper()
			req := httptest.NewRequest("GET", path, nil)
			if partial {
				req.Header.Set("HX-Request", "true")
			}
			w := httptest.NewRecorder()
			e.ServeHTTP(w, req)
			body := w.Body.String()
			if w.Code != 200 || strings.Contains(body, "<main>") == partial {
				t.Fatalf("%s: %s", path, body)
			}
			return body
		}
		home := get("/")
		if !strings.Contains(home, "/static/identificacao.svg") || strings.Contains(home, "/static/pet.svg") || strings.Contains(home, "Megui") {
			t.Fatal("a página inicial deve apresentar os usos gerais da tag")
		}
		if !strings.Contains(home, "Passo 1 de 2") || strings.Contains(home, "NFC") || strings.Contains(home, "39,99") {
			t.Fatal(home)
		}
		for model, illustration := range map[string]string{"pet": "pet", "produto": "produto", "outro": "objeto"} {
			step2 := "/?modelo=" + model
			if !strings.Contains(home, `href="`+step2+`"`) {
				t.Fatal("modelo ausente", model)
			}
			review := get(step2)
			if !strings.Contains(review, "/static/"+illustration+".svg") {
				t.Fatal("ilustração incorreta para", model)
			}
			for _, part := range []string{"Passo 2 de 2", "QR Code digital", "Solicitar link", `action="/acesso"`, `name="modelo" value="` + model + `"`, `href="/">← Voltar`} {
				if !strings.Contains(review, part) {
					t.Fatalf("%s sem %s", step2, part)
				}
			}
			if strings.Contains(review, "NFC") || get(step2+"&formato=qr") != review {
				t.Fatal("fluxo digital incorreto", model)
			}
			legacy := get(step2 + "&formato=nfc")
			if !strings.Contains(legacy, "etiquetas NFC estão indisponíveis") || strings.Contains(legacy, `action="/acesso"`) || strings.Contains(legacy, "39,99") {
				t.Fatal(legacy)
			}
		}
	}
}

func TestDraftPage(t *testing.T) {
	e := echo.New()
	Register(e, tags.Service{})
	w := httptest.NewRecorder()
	e.ServeHTTP(w, httptest.NewRequest("GET", "/cadastro?modelo=pet", nil))
	for _, part := range []string{"width=device-width", `data-model="pet"`, `id="preview" hidden`, `type="checkbox"`, "editor.js"} {
		if w.Code != 200 || !strings.Contains(w.Body.String(), part) {
			t.Errorf("cadastro sem %s", part)
		}
	}
}

func TestRetentionPolicy(t *testing.T) {
	e := echo.New()
	Register(e, tags.Service{})
	w := httptest.NewRecorder()
	e.ServeHTTP(w, httptest.NewRequest("GET", "/politica-de-retencao", nil))
	if w.Code != 200 {
		t.Fatal(w.Code)
	}
	for _, want := range []string{"7 dias após o vencimento", "7 dias após o cancelamento", "exclui permanentemente", "plano gratuito", "teste grátis"} {
		if !strings.Contains(w.Body.String(), want) {
			t.Errorf("política sem %q", want)
		}
	}
	for screen, data := range map[string]any{"customer/dashboard": views.Dashboard{}, "customer/subscription": views.Subscription{}, "public/home": views.Home{Step: 1}} {
		var out strings.Builder
		if err := pages.execute(&out, screen, data, views.Session{}); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(out.String(), `href="/politica-de-retencao"`) {
			t.Errorf("link ausente em %q", screen)
		}
	}
}

func TestTermsOfUse(t *testing.T) {
	e := echo.New()
	Register(e, tags.Service{})
	w := httptest.NewRecorder()
	e.ServeHTTP(w, httptest.NewRequest("GET", "/termos-de-uso", nil))
	if w.Code != 200 {
		t.Fatal(w.Code)
	}
	for _, want := range []string{"Termos de Uso", "90 dias de antecedência", "período pago e não utilizado", "direito de arrependimento", "/politica-de-retencao", "substituir as etiquetas"} {
		if !strings.Contains(w.Body.String(), want) {
			t.Errorf("termos sem %q", want)
		}
	}
	for screen, data := range map[string]any{"auth/signup": views.Auth{}, "customer/dashboard": views.Dashboard{}, "customer/subscription": views.Subscription{}, "public/home": views.Home{Step: 1}} {
		var out strings.Builder
		if err := pages.execute(&out, screen, data, views.Session{}); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(out.String(), `href="/termos-de-uso"`) {
			t.Errorf("link ausente em %q", screen)
		}
	}
}
