package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/w-brunette/ptag/src/internal/access"
	"github.com/w-brunette/ptag/src/internal/admin"
	"github.com/w-brunette/ptag/src/internal/config"
	"github.com/w-brunette/ptag/src/internal/documents"
	"github.com/w-brunette/ptag/src/internal/web"
	"github.com/w-brunette/ptag/src/tags"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func main() {
	if err := run(); err != nil {
		slog.Error("falha na aplicação", "erro", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: cfg.LogLevel})))
	delivery := access.Mailer(cfg.SMTP)
	if cfg.SESFrom != "" {
		delivery, err = access.SES(context.Background(), cfg.SESFrom)
		if err != nil {
			return err
		}
	}
	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{Logger: logger.Discard})
	if err != nil {
		return errors.New("não foi possível conectar ao PostgreSQL, confira DATABASE_URL e a disponibilidade do banco")
	}
	pool, err := db.DB()
	if err != nil {
		return err
	}
	defer pool.Close()
	pool.SetMaxOpenConns(cfg.MaxOpenConns)
	pool.SetMaxIdleConns(cfg.MaxIdleConns)

	e := echo.New()
	e.Use(web.Security(cfg.PublicURL, cfg.TrustedProxy))
	e.HideBanner = true
	e.HidePort = true
	slog.Info("iniciando PTAG", "env", cfg.Environment, "addr", cfg.HTTPAddr, "pix_habilitado", cfg.Pix.Key != "" && cfg.AdminEmail != "")
	e.Server.ReadHeaderTimeout = 5 * time.Second
	e.Server.ReadTimeout = 15 * time.Second
	e.Server.IdleTimeout = 60 * time.Second
	e.Server.WriteTimeout = 15 * time.Second
	service := tags.New(db)
	web.Register(e, service)
	digital := web.Digital{Documents: documents.Renderer{},
		Origin: cfg.PublicURL, Tags: service, Admin: admin.New(db, cfg.AdminEmail), Pix: cfg.Pix,
		Local:  cfg.SESFrom == "" && cfg.SMTP.Addr == "",
		Access: access.New(db, cfg.AdminEmail, delivery.Links(cfg.PublicURL)),
	}
	digital.Register(e)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	alerts := access.NewAlerts(db, cfg.PublicURL, delivery)
	go alerts.Run(ctx)
	done := make(chan error, 1)
	go func() { done <- e.Start(cfg.HTTPAddr) }()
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
