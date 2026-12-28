package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCallback(t *testing.T) {
	for _, tc := range []struct {
		query  string
		status int
		code   string
	}{
		{"state=wrong&code=test", 400, ""},
		{"state=ok&error=denied&code=test", 200, ""},
		{"state=ok&code=test", 200, "test"},
	} {
		ch := make(chan string, 1)
		w := httptest.NewRecorder()
		callback("ok", ch).ServeHTTP(w, httptest.NewRequest("GET", redirectURI+"?"+tc.query, nil))
		if w.Code != tc.status {
			t.Fatal(w.Code)
		}
		select {
		case code := <-ch:
			if tc.status != 200 || code != tc.code {
				t.Fatal(code)
			}
		default:
			if tc.status == 200 {
				t.Fatal("retorno ausente")
			}
		}
	}
}
func TestExchange(t *testing.T) {
	c := &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
		body := ""
		switch r.URL.String() {
		case "https://www.reddit.com/api/v1/access_token":
			id, password, ok := r.BasicAuth()
			if !ok || id != "app" || password != "" || r.FormValue("code") != "abc" || r.FormValue("redirect_uri") != redirectURI {
				t.Fatal("troca inválida")
			}
			body = `{"access_token":"temporary"}`
		case "https://oauth.reddit.com/api/v1/me":
			if r.Header.Get("Authorization") != "Bearer temporary" {
				t.Fatal("token ausente")
			}
			body = `{"name":"teste"}`
		default:
			t.Fatal("URL inesperada")
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}
	user, token, err := exchange(c, "app", "abc")
	if err != nil || user != "teste" || token != "temporary" {
		t.Fatal(err)
	}
}

func TestLoginOnly(t *testing.T) {
	if run("", true, "", true) == nil {
		t.Fatal("teste e publicação simultâneos")
	}
	for _, id := range []string{"PTAG", "u/teste", "email@example.com"} {
		t.Setenv("REDDIT_CLIENT_ID", id)
		if err := run("", false, "", true); err == nil || !strings.Contains(err.Error(), "Client ID") {
			t.Fatal(err)
		}
	}
}
