package web

import (
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/w-brunette/ptag/src/internal/access"
)

func TestSecurity(t *testing.T) {
	const origin = "https://ptag.example"
	e := echo.New()
	e.Use(Security(origin, netip.MustParseAddr("127.0.0.1")))
	e.POST("/entrar", func(c echo.Context) error { return c.NoContent(204) })
	for _, tc := range []struct {
		name   string
		change func(*http.Request)
		status int
	}{
		{"proxy HTTPS", func(*http.Request) {}, 204},
		{"sem proxy", func(r *http.Request) { r.RemoteAddr = "192.0.2.7:4321" }, 403},
		{"HTTP", func(r *http.Request) { r.Header.Set("X-Forwarded-Proto", "http") }, 403},
		{"sem IP", func(r *http.Request) { r.Header.Del("X-Real-IP") }, 403},
		{"IP inválido", func(r *http.Request) { r.Header.Set("X-Real-IP", "invalid") }, 400},
		{"host diferente", func(r *http.Request) { r.Host = "outro.example" }, 403},
		{"sem origem", func(r *http.Request) { r.Header.Del("Origin") }, 403},
		{"outra origem", func(r *http.Request) { r.Header.Set("Origin", "https://outro.example") }, 403},
		{"origem HTTP", func(r *http.Request) { r.Header.Set("Origin", "http://ptag.example") }, 403},
		{"origem duplicada", func(r *http.Request) { r.Header.Add("Origin", origin) }, 403},
		{"cross-site", func(r *http.Request) { r.Header.Set("Sec-Fetch-Site", "cross-site") }, 403},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest("POST", "http://ptag.example/entrar", nil)
			r.RemoteAddr = "127.0.0.1:1234"
			r.Header.Set("X-Real-IP", "192.0.2.1")
			r.Header.Set("X-Forwarded-Proto", "https")
			r.Header.Set("Origin", origin)
			tc.change(r)
			w := httptest.NewRecorder()
			e.ServeHTTP(w, r)
			if w.Code != tc.status {
				t.Fatalf("status %d, esperado %d", w.Code, tc.status)
			}
			if tc.status == 204 && (w.Header().Get("Strict-Transport-Security") == "" || !strings.Contains(w.Header().Get("Content-Security-Policy"), "frame-ancestors 'none'") || w.Header().Get("Referrer-Policy") != "strict-origin") {
				t.Fatal("cabeçalhos ausentes")
			}
		})
	}
}

func TestRequestLimits(t *testing.T) {
	ip := netip.MustParseAddr("192.0.2.1")
	now := time.Unix(125, 0)
	for _, tc := range []struct {
		path  string
		limit int
	}{{"/entrar", 10}, {"/confirmar", 30}, {"/t/:id/mensagem", 5}, {"/minhas/nova", 180}} {
		var l requestLimits
		for i := 0; i < tc.limit; i++ {
			if l.check(ip, "POST", tc.path, now) != 0 {
				t.Fatal("bloqueio antecipado", tc.path)
			}
		}
		path := tc.path
		if path == "/entrar" {
			path = "/acesso"
		}
		if l.check(ip, "POST", path, now) != 55 || l.check(ip.Next(), "POST", path, now) != 0 || l.check(ip, "POST", path, now.Add(time.Minute)) != 0 {
			t.Fatal("limite incorreto", path)
		}
	}
}

func TestSessionCookie(t *testing.T) {
	for _, age := range []int{86400, -1} {
		d := Digital{Origin: "https://ptag.example"}
		cookie := d.sessionCookie("session", age)
		if !cookie.HttpOnly || !cookie.Secure || cookie.SameSite != http.SameSiteLaxMode || cookie.Path != "/" || cookie.Domain != "" || cookie.MaxAge != age {
			t.Fatal("cookie incorreto")
		}
	}
}

func TestHTTPRateLimit(t *testing.T) {
	e := echo.New()
	const origin = "http://example.test"
	e.Use(security(origin, netip.Addr{}, func() time.Time { return time.Unix(125, 0) }))
	for _, path := range []string{"/entrar", "/acesso"} {
		e.POST(path, func(c echo.Context) error { return c.NoContent(204) })
	}
	for i := 0; i <= 10; i++ {
		path := "/entrar"
		if i == 10 {
			path = "/acesso"
		}
		r := httptest.NewRequest("POST", origin+path, nil)
		r.Header.Set("Origin", origin)
		r.Header.Set("X-Real-IP", netip.AddrFrom4([4]byte{192, 0, 2, byte(i)}).String())
		w := httptest.NewRecorder()
		e.ServeHTTP(w, r)
		if i < 10 && w.Code != 204 {
			t.Fatal("bloqueio antecipado", i, w.Code)
		}
		if i == 10 && (w.Code != 429 || w.Header().Get("Retry-After") != "55") {
			t.Fatal("limite HTTP incorreto", w.Code)
		}
	}
}

func TestLocalLoginOrigin(t *testing.T) {
	const origin = "http://127.0.0.1:8080"
	e := echo.New()
	e.Use(Security(origin, netip.Addr{}))
	Digital{Origin: origin, Access: access.Service{}}.Register(e)
	for _, tc := range []struct {
		host, origin string
		status       int
	}{
		{"localhost:8080", "http://localhost:8080", 200},
		{"127.0.0.1:8080", origin, 200},
		{"localhost:8080", origin, 403},
		{"localhost:8080", "http://localhost:8081", 403},
		{"localhost:8081", "http://localhost:8081", 403},
		{"localhost:8080", "", 403},
		{"other.test:8080", "http://other.test:8080", 403},
	} {
		t.Run(tc.host+"_"+tc.origin, func(t *testing.T) {
			// Invalid email exercises the form without contacting PostgreSQL or SES.
			r := httptest.NewRequest("POST", "http://"+tc.host+"/entrar", strings.NewReader("email=invalid"))
			r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			r.Header.Set("Origin", tc.origin)
			w := httptest.NewRecorder()
			e.ServeHTTP(w, r)
			if w.Code != tc.status {
				t.Fatalf("status %d, esperado %d", w.Code, tc.status)
			}
			if tc.status == 200 && !strings.Contains(w.Body.String(), "Confira o endereço") {
				t.Fatal("formulário não processado")
			}
		})
	}
}
