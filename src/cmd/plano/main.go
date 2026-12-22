// Command plano manages manual subscriptions using the operator's database access.
package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/w-brunette/ptag/src/internal/config"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
func run(args []string) error {
	if len(args) != 2 || strings.TrimSpace(args[0]) == "" {
		return fmt.Errorf("uso: plano EMAIL AAAA-MM-DD|gratuito")
	}
	var until *time.Time
	if args[1] != "gratuito" {
		date, err := time.Parse("2006-01-02", args[1])
		if err != nil || !date.After(time.Now()) {
			return fmt.Errorf("informe uma data futura de término (00:00 UTC) ou gratuito")
		}
		until = &date
	}
	dsn, err := config.DatabaseURL()
	if err != nil {
		return err
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{Logger: logger.Discard})
	if err != nil {
		return fmt.Errorf("falha na conexão com o banco")
	}
	pool, err := db.DB()
	if err != nil {
		return err
	}
	defer pool.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	result := db.WithContext(ctx).Exec("UPDATE customers SET personal_until=? WHERE email=?", until, strings.ToLower(strings.TrimSpace(args[0])))
	if result.Error != nil {
		return fmt.Errorf("falha ao atualizar plano, confira a migração personal")
	}
	if result.RowsAffected != 1 {
		return fmt.Errorf("conta não encontrada, confirme o e-mail antes de ativar o plano")
	}
	fmt.Println("Plano atualizado:", args[1])
	return nil
}
