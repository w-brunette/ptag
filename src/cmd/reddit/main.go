// Comando local para enviar publicações personalizadas por comunidade.
package main

import (
	"context"
	"embed"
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
	community := flag.String("comunidade", "", "comunidades separadas por vírgula")
	publish := flag.Bool("publicar", false, "enviar pela API do Reddit após aprovação para esse uso")
	flair := flag.String("categoria", "", "identificador da categoria exigida pela comunidade")
	flag.Parse()
	if err := run(*community, *publish, *flair); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

//go:embed posts/*.txt
var drafts embed.FS

var validCommunity = regexp.MustCompile(`^[a-z0-9_]{2,21}$`)

func prepare(list string, flair string) ([]url.Values, error) {
	var names []string
	seen := map[string]bool{}
	for _, raw := range strings.Split(list, ",") {
		name := strings.TrimSpace(strings.TrimPrefix(strings.ToLower(strings.TrimSpace(raw)), "r/"))
		if !validCommunity.MatchString(name) {
			return nil, fmt.Errorf("comunidade inválida %q", raw)
		}
		if !seen[name] {
			names = append(names, name)
			seen[name] = true
		}
	}
	if flair != "" && len(names) > 1 {
		return nil, errors.New("a categoria é específica de uma comunidade. Envie separadamente com -categoria")
	}
	var forms []url.Values
	bodies := map[string]string{}
	for _, name := range names {
		path := "posts/" + name + ".txt"
		data, err := drafts.ReadFile(path)
		if err != nil {
			if len(names) > 1 {
				return nil, fmt.Errorf("crie um texto próprio para r/%s em src/cmd/reddit/%s antes de publicar em lote", name, path)
			}
			data = []byte(post)
		}
		title, body, ok := strings.Cut(strings.TrimSpace(strings.ReplaceAll(string(data), "\r\n", "\n")), "\n\n")
		if !ok || strings.Contains(title, "\n") {
			return nil, fmt.Errorf("revise o título e o texto de r/%s", name)
		}
		key := strings.ToLower(strings.Join(strings.Fields(body), " "))
		if other := bodies[key]; other != "" {
			return nil, fmt.Errorf("texto repetido em r/%s e r/%s", other, name)
		}
		bodies[key] = name
		form := url.Values{"api_type": {"json"}, "kind": {"self"}, "sr": {name}, "title": {title}, "text": {body}, "resubmit": {"false"}}
		if flair != "" {
			form.Set("flair_id", flair)
		}
		forms = append(forms, form)
	}
	return forms, nil
}

func run(community string, publish bool, flair string) error {
	if strings.TrimSpace(community) == "" && !publish {
		fmt.Println(post)
		fmt.Println("Prévia local. Nada foi enviado.")
		return nil
	}
	forms, err := prepare(community, flair)
	if err != nil {
		return err
	}
	for _, form := range forms {
		fmt.Printf("r/%s\n%s\n\n%s\n\n", form.Get("sr"), form.Get("title"), form.Get("text"))
	}
	if !publish {
		fmt.Println("Prévia local. Nada foi enviado.")
		return nil
	}
	user, token := os.Getenv("REDDIT_USER"), os.Getenv("REDDIT_ACCESS_TOKEN")
	if user == "" || token == "" {
		return errors.New("configure REDDIT_USER e REDDIT_ACCESS_TOKEN no ambiente local")
	}
	client := &http.Client{Timeout: 20 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	for _, form := range forms {
		community := form.Get("sr")
		link, err := submit(client, user, token, form)
		if err != nil {
			return fmt.Errorf("envio interrompido em r/%s, %w", community, err)
		}
		fmt.Println("Publicação enviada para r/"+community, link)
	}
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
