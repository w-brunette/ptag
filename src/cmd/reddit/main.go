// Comando local para enviar uma publicação de texto por vez.
package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"runtime"
	"strings"
	"time"
)

//go:embed post.txt
var post string

func main() {
	community := flag.String("comunidade", "", "nome da comunidade sem r/")
	publish := flag.Bool("publicar", false, "enviar pela API do Reddit após aprovação para esse uso")
	flair := flag.String("categoria", "", "identificador da categoria exigida pela comunidade")
	flag.Parse()
	if err := run(*community, *publish, *flair); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(community string, publish bool, flair string) error {
	title, body, _ := strings.Cut(strings.TrimSpace(post), "\n\n")
	fmt.Println(post)
	if !publish {
		fmt.Println("Prévia local. Nada foi enviado.")
		return nil
	}
	if !regexp.MustCompile(`^[a-zA-Z0-9_]{2,21}$`).MatchString(community) {
		return errors.New("informe uma comunidade com -comunidade, sem r/")
	}
	user, token := os.Getenv("REDDIT_USER"), os.Getenv("REDDIT_ACCESS_TOKEN")
	if user == "" || token == "" {
		return errors.New("configure REDDIT_USER e REDDIT_ACCESS_TOKEN no ambiente local")
	}
	form := url.Values{"api_type": {"json"}, "kind": {"self"}, "sr": {community}, "title": {title}, "text": {body}, "resubmit": {"false"}}
	if flair != "" {
		form.Set("flair_id", flair)
	}
	client := &http.Client{Timeout: 20 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	link, err := submit(client, user, token, form)
	if err != nil {
		return err
	}
	fmt.Println("Publicação enviada para r/"+community, link)
	return nil
}

func submit(client *http.Client, user, token string, form url.Values) (string, error) {
	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, "https://oauth.reddit.com/api/submit", strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("User-Agent", runtime.GOOS+":br.com.wevb.ptag:v1.0 (by /u/"+user+")")
	resp, err := client.Do(req)
	if err != nil {
		return "", errors.New("envio sem confirmação. Confira a conta antes de repetir")
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return "", fmt.Errorf("Reddit respondeu com HTTP %d. Confira a conta antes de repetir", resp.StatusCode)
	}
	var result struct {
		JSON struct {
			Errors [][]string
			Data   struct{ URL string }
		}
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&result); err == nil {
		if len(result.JSON.Errors) > 0 && len(result.JSON.Errors[0]) > 0 {
			return "", fmt.Errorf("publicação recusada pelo Reddit (%s)", result.JSON.Errors[0][0])
		}
		if len(result.JSON.Errors) == 0 && result.JSON.Data.URL != "" {
			return result.JSON.Data.URL, nil
		}
	}
	return "", errors.New("resposta sem confirmação. Confira a conta antes de repetir")
}
