package config

import (
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/mail"
	"net/netip"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/w-brunette/ptag/src/internal/pix"
)

type Config struct {
	Pix          pix.Recipient
	AdminEmail   string
	Environment  string
	TrustedProxy netip.Addr
	HTTPAddr     string
	PublicURL    string
	DatabaseURL  string
	MaxOpenConns int
	MaxIdleConns int
	LogLevel     slog.Level
	SESFrom      string
	SMTP         SMTP
}

type SMTP struct {
	Addr, From, User, Password string
}

func Load() (Config, error) {
	return load(os.Getenv)
}

func load(get func(string) string) (Config, error) {
	c := Config{
		Environment: get("APP_ENV"),
		AdminEmail:  strings.ToLower(strings.TrimSpace(get("ADMIN_EMAIL"))),
		HTTPAddr:    get("HTTP_ADDR"),
		PublicURL:   get("PUBLIC_URL"),

		SESFrom: get("SES_FROM"),
		SMTP:    SMTP{Addr: get("SMTP_ADDR"), From: get("SMTP_FROM"), User: get("SMTP_USER")},
	}
	recipient, pixErr := pix.New(get("PIX_KEY"), get("PIX_NAME"), get("PIX_CITY"))
	if pixErr != nil {
		return Config{}, pixErr
	}
	c.Pix = recipient
	if c.AdminEmail != "" {
		a, err := mail.ParseAddress(c.AdminEmail)
		if err != nil || a.Address != c.AdminEmail || len(c.AdminEmail) > 254 {
			return Config{}, errors.New("ADMIN_EMAIL deve ser um único endereço de e-mail")
		}
	}
	switch c.Environment {
	case "":
		c.Environment = "development"
	case "development", "production":
	default:
		return Config{}, errors.New("APP_ENV deve ser development ou production")
	}
	var err error
	c.DatabaseURL, err = secret(get, "DATABASE_URL")
	if err != nil {
		return Config{}, err
	}
	c.SMTP.Password, err = secret(get, "SMTP_PASSWORD")
	if err != nil {
		return Config{}, err
	}
	if strings.TrimSpace(c.DatabaseURL) == "" {
		return Config{}, errors.New("defina DATABASE_URL")
	}
	if c.HTTPAddr == "" {
		c.HTTPAddr = "127.0.0.1:8080"
	}
	if !validAddr(c.HTTPAddr, true) {
		return Config{}, errors.New("HTTP_ADDR deve conter endereço e porta válida")
	}
	if c.PublicURL == "" && c.Environment == "development" {
		c.PublicURL = "http://" + c.HTTPAddr
	}
	u, err := url.Parse(c.PublicURL)
	if err != nil ||
		u.Hostname() == "" || u.Hostname() == "0.0.0.0" || u.Hostname() == "::" ||
		u.User != nil || (u.Path != "" && u.Path != "/") || u.RawPath != "" ||
		strings.ContainsAny(c.PublicURL, "?#") || (u.Scheme != "http" && u.Scheme != "https") ||
		strings.HasSuffix(u.Host, ":") || (u.Port() != "" && !validPort(u.Port())) {
		return Config{}, errors.New("defina PUBLIC_URL com a origem pública HTTP ou HTTPS, sem caminho")
	}
	if c.Environment == "production" && u.Scheme != "https" {
		return Config{}, errors.New("PUBLIC_URL deve usar HTTPS em produção")
	}
	c.PublicURL = u.Scheme + "://" + u.Host

	c.MaxOpenConns, err = connectionLimit(get("DB_MAX_OPEN_CONNS"), 25, 1)
	if err != nil {
		return Config{}, errors.New("DB_MAX_OPEN_CONNS deve ser um inteiro positivo")
	}
	c.MaxIdleConns, err = connectionLimit(get("DB_MAX_IDLE_CONNS"), min(5, c.MaxOpenConns), 0)
	if err != nil || c.MaxIdleConns > c.MaxOpenConns {
		return Config{}, errors.New("DB_MAX_IDLE_CONNS deve ser um inteiro entre 0 e DB_MAX_OPEN_CONNS")
	}
	switch strings.ToLower(get("LOG_LEVEL")) {
	case "debug":
		c.LogLevel = slog.LevelDebug
	case "", "info":
		c.LogLevel = slog.LevelInfo
	case "warn":
		c.LogLevel = slog.LevelWarn
	case "error":
		c.LogLevel = slog.LevelError
	default:
		return Config{}, errors.New("LOG_LEVEL inválido, use debug, info, warn ou error")
	}
	if err := c.validateMail(); err != nil {
		return Config{}, err
	}
	if raw := get("TRUSTED_PROXY_IP"); raw != "" || c.Environment == "production" {
		proxy, err := netip.ParseAddr(raw)
		if err != nil || proxy.Zone() != "" || proxy.IsUnspecified() || proxy.IsMulticast() {
			return Config{}, errors.New("defina TRUSTED_PROXY_IP com o IP do proxy HTTPS")
		}
		c.TrustedProxy = proxy.Unmap()
		if !strings.HasPrefix(c.PublicURL, "https://") {
			return Config{}, errors.New("TRUSTED_PROXY_IP exige PUBLIC_URL com HTTPS")
		}
	}
	return c, nil
}

func connectionLimit(raw string, fallback, minimum int) (int, error) {
	if raw == "" {
		return fallback, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < minimum {
		return 0, errors.New("limite inválido")
	}
	return n, nil
}

func validAddr(addr string, allowEmptyHost bool) bool {
	host, port, err := net.SplitHostPort(addr)
	return err == nil && (allowEmptyHost || host != "") && validPort(port)
}

func validPort(port string) bool {
	n, err := strconv.ParseUint(port, 10, 16)
	return err == nil && n > 0
}

func (c Config) validateMail() error {
	if c.SESFrom != "" && c.SMTP.Addr != "" {
		return errors.New("configure SES_FROM ou SMTP_ADDR, apenas um por vez")
	}
	if c.SMTP.Addr != "" {
		if !validAddr(c.SMTP.Addr, false) {
			return errors.New("SMTP_ADDR deve conter host e porta válida")
		}
		if (c.SMTP.User == "") != (c.SMTP.Password == "") {
			return errors.New("configure SMTP_USER e SMTP_PASSWORD juntos")
		}
		return validateSender("SMTP_FROM", c.SMTP.From)
	}
	if c.SMTP.From != "" || c.SMTP.User != "" || c.SMTP.Password != "" {
		return errors.New("defina SMTP_ADDR para usar SMTP")
	}
	if c.SESFrom != "" {
		return validateSender("SES_FROM", c.SESFrom)
	}
	if c.Environment == "production" {
		return errors.New("defina SES_FROM ou SMTP_ADDR em produção")
	}
	return nil
}

func validateSender(name, from string) error {
	address, err := mail.ParseAddress(from)
	if err != nil || address.Address != from {
		return fmt.Errorf("%s deve conter apenas o endereço do remetente", name)
	}
	return nil
}

func secret(get func(string) string, key string) (string, error) {
	value, path := get(key), get(key+"_FILE")
	if path == "" {
		return value, nil
	}
	if value != "" {
		return "", fmt.Errorf("configure apenas %s ou %s_FILE", key, key)
	}
	data, err := os.ReadFile(path)
	if err != nil || len(strings.TrimSpace(string(data))) == 0 {
		return "", fmt.Errorf("verifique o arquivo indicado por %s_FILE", key)
	}
	return strings.TrimRight(string(data), "\r\n"), nil
}

// DatabaseURL is shared by administrative commands that do not serve HTTP.
func DatabaseURL() (string, error) {
	dsn, err := secret(os.Getenv, "DATABASE_URL")
	if err == nil && strings.TrimSpace(dsn) == "" {
		return "", errors.New("defina DATABASE_URL")
	}
	return dsn, err
}
