package main

import (
	"fmt"
	"net/url"
	"os"
	"testing"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestPlanPostgres(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("defina TEST_DATABASE_URL")
	}
	u, err := url.Parse(dsn)
	if err != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") {
		t.Fatal("URL de teste inválida")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	pool, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	schema := fmt.Sprintf("ptag_plan_%d", time.Now().UnixNano())
	if err = db.Exec("CREATE SCHEMA " + schema).Error; err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := db.Exec("DROP SCHEMA " + schema + " CASCADE").Error; err != nil {
			t.Error(err)
		}
	}()
	table := schema + ".customers"
	if err = db.Exec("CREATE TABLE " + table + " (email text PRIMARY KEY,personal_until timestamptz)").Error; err != nil {
		t.Fatal(err)
	}
	if err = db.Exec("INSERT INTO " + table + "(email) VALUES ('pilot@example.org')").Error; err != nil {
		t.Fatal(err)
	}
	query := u.Query()
	query.Set("search_path", schema)
	u.RawQuery = query.Encode()
	t.Setenv("DATABASE_URL", u.String())
	t.Setenv("DATABASE_URL_FILE", "")
	future := time.Now().UTC().AddDate(1, 0, 0).Format("2006-01-02")
	for _, arg := range []string{future, future, "gratuito"} {
		if err := run([]string{"PILOT@example.org", arg}); err != nil {
			t.Fatal(err)
		}
		var active bool
		if err := db.Raw("SELECT coalesce(personal_until>now(),false) FROM " + table).Scan(&active).Error; err != nil || active != (arg == future) {
			t.Fatal("plano incorreto", err)
		}
	}
	if run([]string{"absent@example.org", future}) == nil {
		t.Fatal("conta ausente")
	}
}
