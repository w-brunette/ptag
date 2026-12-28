package main

import (
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"testing/fstest"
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
	drafts := fstest.MapFS{
		"brdev.txt":      {Data: []byte("Título\n\nTexto")},
		"saasbrasil.txt": {Data: []byte("Outro\r\n\r\nCorpo")},
		"notas.md":       {}, "arquivo/ignorado.txt": {},
	}
	forms, err := prepare(drafts, "", "")
	if err != nil || len(forms) != 2 || forms[0].Get("sr") != "brdev" || forms[1].Get("sr") != "saasbrasil" || forms[1].Get("text") != "Corpo" || checkDuplicates(forms) != nil {
		t.Fatal(forms, err)
	}
	for _, filter := range []string{"brdev,", "../test", "semrascunho"} {
		if _, err := prepare(drafts, filter, ""); err == nil {
			t.Fatal(filter)
		}
	}
	if _, err := prepare(drafts, "", "id"); err == nil {
		t.Fatal("categoria compartilhada")
	}
	forms, err = prepare(drafts, "r/BrDev,brdev", "id")
	if err != nil || len(forms) != 1 || forms[0].Get("flair_id") != "id" {
		t.Fatal(forms, err)
	}
	drafts["outro.txt"] = &fstest.MapFile{Data: []byte("Outro título\n\nTEXTO")}
	forms, err = prepare(drafts, "", "")
	if err != nil || checkDuplicates(forms) == nil {
		t.Fatal(forms, err)
	}
	drafts["nome inválido.txt"] = &fstest.MapFile{}
	if _, err := prepare(drafts, "", ""); err == nil {
		t.Fatal("arquivo inválido")
	}
	if _, err := prepare(fstest.MapFS{}, "", ""); err == nil {
		t.Fatal("pasta vazia")
	}
}
