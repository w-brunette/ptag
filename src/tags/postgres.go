package tags

import (
	"github.com/w-brunette/ptag/src/tags/internal/application"
	"github.com/w-brunette/ptag/src/tags/internal/infrastructure/postgres"
	"gorm.io/gorm"
)

func New(db *gorm.DB) Service {
	repo := postgres.Repository{DB: db}
	return Service{reader: application.Reader{Repo: repo}, manager: application.NewManager(repo, preparePhoto)}
}
