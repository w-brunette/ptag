package main

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

const address = "127.0.0.1:18765"
const redirectURI = "http://" + address + "/callback"

func callback(state string, result chan<- string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /callback", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		q := r.URL.Query()
		if r.Method != "GET" || r.Host != address || q.Get("state") != state {
			http.Error(w, "Retorno inválido.", 400)
			return
		}
		code := q.Get("code")
		if q.Get("error") != "" {
			code = ""
		}
		select {
		case result <- code:
			fmt.Fprint(w, "Volte ao PTAG para conferir o resultado. Pode fechar esta aba.")
		default:
			http.Error(w, "Retorno já recebido.", 409)
		}
	})
	return mux
}

func authorize(client *http.Client, id string, publish bool) (string, string, error) {
	id = strings.TrimSpace(id)
	if id == "" || strings.EqualFold(id, "ptag") || strings.ContainsAny(id, "@ /:") {
		return "", "", errors.New("use o Client ID gerado em https://www.reddit.com/prefs/apps para o aplicativo instalado. Nome, usuário e e-mail não são válidos")
	}
	listener, err := net.Listen("tcp4", address)
	if err != nil {
		return "", "", err
	}
	state := rand.Text()
	result := make(chan string, 1)
	server := http.Server{Handler: callback(state, result), ReadHeaderTimeout: 5 * time.Second}
	failed := make(chan error, 1)
	go func() { failed <- server.Serve(listener) }()
	defer server.Close()
	scope := "identity"
	if publish {
		scope += " submit"
		fmt.Println("Ao autorizar, o envio começa.")
	} else {
		fmt.Println("Teste de login sem publicação.")
	}
	params := url.Values{"client_id": {id}, "response_type": {"code"}, "state": {state}, "redirect_uri": {redirectURI}, "duration": {"temporary"}, "scope": {scope}}
	link := "https://www.reddit.com/api/v1/authorize?" + params.Encode()
	fmt.Println("Se o navegador não abrir, acesse", link)
	cmd := exec.Command("xdg-open", link)
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", link)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", link)
	}
	if cmd.Start() == nil {
		go cmd.Wait()
	}
	select {
	case err := <-failed:
		return "", "", err
	case <-time.After(3 * time.Minute):
		return "", "", errors.New("tempo esgotado para autorizar o Reddit")
	case code := <-result:
		if code == "" {
			return "", "", errors.New("autorização recusada ou incompleta")
		}
		return exchange(client, id, code)
	}
}

func exchange(client *http.Client, id, code string) (string, string, error) {
	form := url.Values{"grant_type": {"authorization_code"}, "code": {code}, "redirect_uri": {redirectURI}}
	req, err := http.NewRequestWithContext(context.Background(), "POST", "https://www.reddit.com/api/v1/access_token", strings.NewReader(form.Encode()))
	if err != nil {
		return "", "", err
	}
	req.SetBasicAuth(id, "")
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	var token struct {
		Access string `json:"access_token"`
	}
	if err := oauthJSON(client, req, &token); err != nil {
		return "", "", err
	}
	if token.Access == "" {
		return "", "", errors.New("Reddit não forneceu o token. Confira o ID e a URL de retorno")
	}
	req, err = http.NewRequest("GET", "https://oauth.reddit.com/api/v1/me", nil)
	if err != nil {
		return "", "", err
	}
	req.Header.Set("Authorization", "Bearer "+token.Access)
	var profile struct{ Name string }
	if err := oauthJSON(client, req, &profile); err != nil {
		return "", "", err
	}
	if profile.Name == "" {
		return "", "", errors.New("conta do Reddit não identificada")
	}
	return profile.Name, token.Access, nil
}

func oauthJSON(client *http.Client, req *http.Request, dest any) error {
	req.Header.Set("User-Agent", runtime.GOOS+":br.com.wevb.ptag:v1.0")
	resp, err := client.Do(req)
	if err != nil {
		return errors.New("falha de conexão durante autorização do Reddit")
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("autorização do Reddit falhou (HTTP %d)", resp.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(dest)
}
