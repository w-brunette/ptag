package admin

import (
	"github.com/w-brunette/ptag/src/internal/admin/internal/application"
	"github.com/w-brunette/ptag/src/internal/admin/internal/infrastructure/postgres"
	"gorm.io/gorm"
)

type Service = application.Service

func New(db *gorm.DB, adminEmail string) Service {
	repo := postgres.New(db, adminEmail)
	return application.New(repo, repo, repo, repo)
}
