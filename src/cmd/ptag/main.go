package main

import (
	"context"
	"errors"
	"github.com/w-brunette/ptag/src/internal/access"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/w-brunette/ptag/src/internal/tags"
	"github.com/w-brunette/ptag/src/internal/web"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return errors.New("defina DATABASE_URL")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return err
	}
	pool, err := db.DB()
	if err != nil {
		return err
	}
	defer pool.Close()

	e := echo.New()
	e.HideBanner = true
	e.Server.ReadHeaderTimeout = 5 * time.Second
	e.Server.WriteTimeout = 15 * time.Second
	service := tags.New(db)
	web.Register(e, service)
	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	origin := strings.TrimRight(os.Getenv("PUBLIC_URL"), "/")
	if origin == "" {
		origin = "http://" + addr
	}
	u, err := url.Parse(origin)
	if err != nil || u.Hostname() == "" || u.Hostname() == "0.0.0.0" || u.Hostname() == "::" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" || (u.Scheme != "http" && u.Scheme != "https") {
		return errors.New("defina PUBLIC_URL com a origem pública, incluindo protocolo e porta")
	}
	delivery := access.Mailer(origin)
	local := os.Getenv("SMTP_ADDR") == ""
	if from := os.Getenv("SES_FROM"); from != "" {
		if !local {
			return errors.New("configure SES_FROM ou SMTP_ADDR, apenas um por vez")
		}
		delivery, err = access.SES(context.Background(), origin, from)
		if err != nil {
			return err
		}
		local = false
	}
	digital := web.Digital{Origin: origin, Tags: service, Local: local, Access: access.Service{DB: db, Deliver: delivery}}
	digital.Register(e)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	done := make(chan error, 1)
	go func() { done <- e.Start(addr) }()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := e.Shutdown(shutdown); err != nil {
			return err
		}
		if err := <-done; !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	}
}
