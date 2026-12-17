package web

import (
	"fmt"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/w-brunette/ptag/src/internal/tags"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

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

func testDB(t *testing.T) *gorm.DB {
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

	tx := db.Begin()
	t.Cleanup(func() { tx.Rollback() })
	if err := tx.Exec("SET LOCAL search_path TO " + schema).Error; err != nil {
		t.Fatal(err)
	}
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
		if w.Code != code || !strings.Contains(body, want) || strings.Contains(body, "privado") || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("%d: %s", w.Code, body)
		}
	}
	check(404, "indisponível")
	runSQL(`INSERT INTO tag_revisions(tag_id,number,description,fields)
 SELECT id,1,'Megui','[{"label":"Telefone","value":"123","kind":"phone","public":true},{"label":"privado","value":"privado"}]' FROM tags`)
	runSQL("UPDATE tags SET current_revision=1")
	check(200, "tel:123")
	runSQL("INSERT INTO tag_revisions(tag_id,number,description) SELECT id,2,'Novo perfil' FROM tags")
	runSQL("UPDATE tags SET current_revision=2")
	check(200, "Novo perfil")
	runSQL("UPDATE tags SET paused=true")
	check(404, "indisponível")
	runSQL("UPDATE tags SET paused=false, access_until=now()")
	check(404, "indisponível")
	var results []string
	if err := tx.Raw("SELECT coalesce(revision::text,reason) FROM tag_readings ORDER BY read_at").Scan(&results).Error; err != nil {
		t.Fatal(err)
	}
	if strings.Join(results, ",") != "unpublished,1,2,paused,expired" {
		t.Fatal(results)
	}
}
func TestGuestSteps(t *testing.T) {
	e := echo.New()
	Register(e, tags.Service{})
	for _, model := range []string{"pet", "produto", "outro"} {
		for _, format := range []string{"nfc", "qr"} {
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
				step2 := "/?modelo=" + model
				if !strings.Contains(home, `href="`+step2+`"`) {
					t.Fatal("modelo ausente", model)
				}
				options := get(step2)
				if !strings.Contains(options, step2+"&amp;formato="+format) || !strings.Contains(options, "Passo 2 de 3") {
					t.Fatal(options)
				}
				review := get(step2 + "&formato=" + format)
				want := "Emissão gratuita, sem frete"
				if format == "nfc" {
					want = "R$ 39,99 + frete"
				}
				if !strings.Contains(review, want) || (format == "nfc" && !strings.Contains(review, "Simulação")) || (format == "qr" && !strings.Contains(review, "Solicitar link")) || !strings.Contains(review, `href="`+step2+`">← Voltar`) {
					t.Fatal(review)
				}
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
