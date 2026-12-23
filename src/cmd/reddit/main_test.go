package main

import (
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestSubmit(t *testing.T) {
	for _, tt := range []struct{ body, want string }{
		{`{"json":{"errors":[],"data":{"url":"https://reddit.com/r/test/comments/abc"}}}`, "https://reddit.com/r/test/comments/abc"},
		{`{"json":{"errors":[["RATELIMIT","Aguarde",""]]}}`, ""},
		{`{}`, ""},
	} {
		calls := 0
		client := &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
			calls++
			if r.Method != "POST" || r.URL.String() != "https://oauth.reddit.com/api/submit" || r.Header.Get("Authorization") != "Bearer teste" || r.FormValue("sr") != "test" {
				t.Fatal("requisição incorreta")
			}
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(tt.body))}, nil
		})}
		got, err := submit(client, "usuario", "teste", url.Values{"sr": {"test"}})
		if calls != 1 || got != tt.want || (err != nil) != (tt.want == "") {
			t.Fatal(got, err, calls)
		}
	}
}

func TestPrepare(t *testing.T) {
	forms, err := prepare(" SaaSBrasil, r/MicroSaaSBR,saasbrasil ", "")
	if err != nil || len(forms) != 2 || forms[0].Get("sr") != "saasbrasil" || forms[1].Get("sr") != "microsaasbr" || forms[0].Get("text") == forms[1].Get("text") {
		t.Fatal("lista ou textos incorretos", err)
	}
	for _, list := range []string{"", "saasbrasil,", "saasbrasil,../test", "saasbrasil,semrascunho"} {
		if forms, err := prepare(list, ""); err == nil || forms != nil {
			t.Fatal("lista aceita indevidamente", list)
		}
	}
	if _, err := prepare("saasbrasil,microsaasbr", "id"); err == nil {
		t.Fatal("categoria compartilhada")
	}
	forms, err = prepare("test", "id")
	if err != nil || len(forms) != 1 || forms[0].Get("flair_id") != "id" || !strings.HasPrefix(post, forms[0].Get("title")) {
		t.Fatal("envio individual", err)
	}
}
