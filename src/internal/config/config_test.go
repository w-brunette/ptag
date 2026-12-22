package config

import (
	"log/slog"
	"os"
	"strings"
	"testing"
)

func TestDevelopmentDefaults(t *testing.T) {
	c, err := load(func(key string) string {
		if key == "DATABASE_URL" {
			return "postgres://localhost/ptag"
		}
		return ""
	})
	if err != nil {
		t.Fatal(err)
	}
	if c.Environment != "development" || c.HTTPAddr != "127.0.0.1:8080" || c.PublicURL != "http://127.0.0.1:8080" || c.MaxOpenConns != 25 || c.MaxIdleConns != 5 || c.LogLevel != slog.LevelInfo {
		t.Fatal("padrões de desenvolvimento incorretos")
	}
}

func TestProduction(t *testing.T) {
	env := map[string]string{
		"TRUSTED_PROXY_IP": "127.0.0.1", "APP_ENV": "production", "HTTP_ADDR": ":8080", "PUBLIC_URL": "https://ptag.example/",
		"DATABASE_URL": "postgres://db/ptag", "DB_MAX_OPEN_CONNS": "3", "LOG_LEVEL": "warn",
		"SES_FROM": "acesso@ptag.example",
	}
	get := func(key string) string { return env[key] }
	c, err := load(get)
	if err != nil {
		t.Fatal(err)
	}
	if c.PublicURL != "https://ptag.example" || c.MaxOpenConns != 3 || c.MaxIdleConns != 3 || c.LogLevel != slog.LevelWarn || c.SESFrom != env["SES_FROM"] {
		t.Fatal("configuração de produção incorreta")
	}
	delete(env, "SES_FROM")
	env["SMTP_ADDR"] = "smtp.example:587"
	env["SMTP_FROM"] = "acesso@ptag.example"
	env["SMTP_USER"] = "user"
	env["SMTP_PASSWORD"] = "secret"
	env["DB_MAX_IDLE_CONNS"] = "0"
	c, err = load(get)
	if err != nil {
		t.Fatal(err)
	}
	if c.SMTP.Password != "secret" || c.MaxIdleConns != 0 {
		t.Fatal("configuração SMTP ou pool incorreta")
	}
}

func TestInvalidConfig(t *testing.T) {
	for _, tc := range []struct{ key, value, want string }{
		{"TRUSTED_PROXY_IP", "", "TRUSTED_PROXY_IP"},
		{"TRUSTED_PROXY_IP", "0.0.0.0", "TRUSTED_PROXY_IP"},
		{"APP_ENV", "prod", "APP_ENV"},
		{"DATABASE_URL", "", "DATABASE_URL"},
		{"HTTP_ADDR", "localhost", "HTTP_ADDR"},
		{"PUBLIC_URL", "", "PUBLIC_URL"},
		{"PUBLIC_URL", "http://ptag.example", "HTTPS"},
		{"PUBLIC_URL", "https://ptag.example/path", "PUBLIC_URL"},
		{"PUBLIC_URL", "https://user:secret@ptag.example", "PUBLIC_URL"},
		{"PUBLIC_URL", "https://0.0.0.0", "PUBLIC_URL"},
		{"PUBLIC_URL", "https://ptag.example:99999", "PUBLIC_URL"},
		{"DB_MAX_OPEN_CONNS", "0", "DB_MAX_OPEN_CONNS"},
		{"DB_MAX_IDLE_CONNS", "26", "DB_MAX_IDLE_CONNS"},
		{"DB_MAX_IDLE_CONNS", "abc", "DB_MAX_IDLE_CONNS"},
		{"LOG_LEVEL", "verbose", "LOG_LEVEL"},
		{"SES_FROM", "", "SES_FROM"},
		{"SES_FROM", "invalid", "SES_FROM"},
		{"SMTP_ADDR", "smtp.example:587", "SES_FROM"},
	} {
		t.Run(tc.key+"_"+tc.want, func(t *testing.T) {
			env := map[string]string{"APP_ENV": "production", "DATABASE_URL": "postgres://db/ptag", "PUBLIC_URL": "https://ptag.example", "SES_FROM": "acesso@ptag.example"}
			env[tc.key] = tc.value
			_, err := load(func(key string) string { return env[key] })
			if err == nil || !strings.Contains(err.Error(), tc.want) || strings.Contains(err.Error(), "secret") {
				t.Fatalf("esperava erro de %s, recebi %v", tc.want, err)
			}
		})
	}
}

func TestIncompleteSMTP(t *testing.T) {
	env := map[string]string{"DATABASE_URL": "postgres://db/ptag", "SMTP_ADDR": "smtp.example:587"}
	get := func(key string) string { return env[key] }
	if _, err := load(get); err == nil || !strings.Contains(err.Error(), "SMTP_FROM") {
		t.Fatalf("remetente ausente: %v", err)
	}
	env["SMTP_FROM"] = "acesso@ptag.example"
	env["SMTP_USER"] = "user"
	if _, err := load(get); err == nil || !strings.Contains(err.Error(), "SMTP_PASSWORD") {
		t.Fatalf("senha ausente: %v", err)
	}
}

func TestSecretFiles(t *testing.T) {
	path := t.TempDir() + "/password"
	if err := os.WriteFile(path, []byte("secret\n"), 0600); err != nil {
		t.Fatal(err)
	}
	env := map[string]string{"DATABASE_URL_FILE": path}
	get := func(key string) string { return env[key] }
	c, err := load(get)
	if err != nil || c.DatabaseURL != "secret" {
		t.Fatal("falha na leitura do arquivo")
	}
	env["DATABASE_URL"] = "private"
	if _, err = load(get); err == nil || strings.Contains(err.Error(), "private") {
		t.Fatal("configuração ambígua")
	}
	delete(env, "DATABASE_URL")
	env["DATABASE_URL_FILE"] = path + ".missing"
	if _, err = load(get); err == nil || strings.Contains(err.Error(), path) {
		t.Fatal("erro ao validar arquivo ausente")
	}
}

func TestAdminEmail(t *testing.T) {
	env := map[string]string{"DATABASE_URL": "postgres://localhost/demo", "ADMIN_EMAIL": " Admin@Example.org "}
	get := func(key string) string { return env[key] }
	c, err := load(get)
	if err != nil || c.AdminEmail != "admin@example.org" {
		t.Fatal("endereço inválido", err)
	}
	env["ADMIN_EMAIL"] = "*@example.org,other@example.org"
	if _, err = load(get); err == nil {
		t.Fatal("lista inválida")
	}
}
