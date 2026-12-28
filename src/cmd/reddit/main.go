// Comando local para enviar publicações personalizadas por comunidade.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"runtime"
	"strings"
	"time"
)

func main() {
	community := flag.String("comunidade", "", "filtro opcional de comunidades separadas por vírgula (padrão: todas em posts)")
	login := flag.Bool("testar-login", false, "verificar autorização sem publicar")
	publish := flag.Bool("publicar", false, "enviar pela API do Reddit após aprovação para esse uso")
	flair := flag.String("categoria", "", "identificador da categoria exigida pela comunidade")
	flag.Parse()
	if err := run(*community, *publish, *flair, *login); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

var validCommunity = regexp.MustCompile(`^[a-z0-9_]{2,21}$`)

func prepare(drafts fs.FS, list, flair string) ([]url.Values, error) {
	entries, err := fs.ReadDir(drafts, ".")
	if err != nil {
		return nil, err
	}
	files := map[string]string{}
	var names []string
	for _, entry := range entries {
		file := entry.Name()
		if !entry.Type().IsRegular() || !strings.HasSuffix(file, ".txt") {
			continue
		}
		name := strings.ToLower(strings.TrimSuffix(file, ".txt"))
		if !validCommunity.MatchString(name) {
			return nil, fmt.Errorf("nome de comunidade inválido em %q", file)
		}
		if files[name] != "" {
			return nil, fmt.Errorf("comunidade duplicada em %s e %s", files[name], file)
		}
		files[name] = file
		names = append(names, name)
	}
	if len(names) == 0 {
		return nil, errors.New("nenhum arquivo .txt em posts")
	}
	if list != "" {
		names = nil
		seen := map[string]bool{}
		for _, raw := range strings.Split(list, ",") {
			name := strings.TrimPrefix(strings.ToLower(strings.TrimSpace(raw)), "r/")
			if files[name] == "" {
				return nil, fmt.Errorf("comunidade sem arquivo em posts: %q", raw)
			}
			if !seen[name] {
				names = append(names, name)
				seen[name] = true
			}
		}
	}
	if flair != "" && len(names) > 1 {
		return nil, errors.New("a categoria é específica de uma comunidade. Envie separadamente com -categoria")
	}
	var forms []url.Values

	for _, name := range names {
		data, err := fs.ReadFile(drafts, files[name])
		if err != nil {
			return nil, err
		}
		title, body, ok := strings.Cut(strings.TrimSpace(strings.ReplaceAll(string(data), "\r\n", "\n")), "\n\n")
		if !ok || strings.Contains(title, "\n") {
			return nil, fmt.Errorf("revise o título e o texto de r/%s", name)
		}
		form := url.Values{"api_type": {"json"}, "kind": {"self"}, "sr": {name}, "title": {title}, "text": {body}, "resubmit": {"false"}}
		if flair != "" {
			form.Set("flair_id", flair)
		}
		forms = append(forms, form)
	}
	return forms, nil
}

func checkDuplicates(forms []url.Values) error {
	bodies := map[string]string{}
	for _, form := range forms {
		key := strings.ToLower(strings.Join(strings.Fields(form.Get("text")), " "))
		name := form.Get("sr")
		if other := bodies[key]; other != "" {
			return fmt.Errorf("texto repetido em r/%s e r/%s", other, name)
		}
		bodies[key] = name
	}
	return nil
}

func run(community string, publish bool, flair string, login bool) error {
	if login {
		if publish {
			return errors.New("use -testar-login sem -publicar")
		}
		user, _, err := authorize(redditClient(), os.Getenv("REDDIT_CLIENT_ID"), false)
		if err == nil {
			fmt.Println("Login confirmado para u/" + user + ". Nada foi publicado.")
		}
		return err
	}
	forms, err := prepare(os.DirFS("src/cmd/reddit/posts"), community, flair)
	if err != nil {
		return err
	}
	for _, form := range forms {
		fmt.Printf("r/%s\n%s\n\n%s\n\n", form.Get("sr"), form.Get("title"), form.Get("text"))
	}
	if err := checkDuplicates(forms); err != nil {
		if publish {
			return err
		}
		fmt.Fprintln(os.Stderr, "Aviso: envio em lote bloqueado,", err)
	}
	if !publish {
		fmt.Println("Prévia local. Nada foi enviado.")
		return nil
	}
	client := redditClient()
	user, token := os.Getenv("REDDIT_USER"), os.Getenv("REDDIT_ACCESS_TOKEN")
	if os.Getenv("REDDIT_CLIENT_ID") != "" || user == "" || token == "" {
		user, token, err = authorize(client, os.Getenv("REDDIT_CLIENT_ID"), true)
		if err != nil {
			return err
		}
	}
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

func redditClient() *http.Client {
	return &http.Client{Timeout: 20 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}
