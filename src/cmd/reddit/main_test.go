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
