package access

import (
	"github.com/w-brunette/ptag/src/internal/access/internal/application"
	"github.com/w-brunette/ptag/src/internal/access/internal/infrastructure/postgres"
	"github.com/w-brunette/ptag/src/tags"
	"gorm.io/gorm"
)

type Service = application.Service
type Delivery = application.Delivery
type Alerts = application.Alerts

func New(db *gorm.DB, adminEmail string, deliver Delivery) Service {
	repo := postgres.New(db, adminEmail)
	return application.New(adminEmail, repo, repo, deliver, tags.ValidModel)
}

func NewAlerts(db *gorm.DB, origin string, send SendMail) Alerts {
	return application.NewAlerts(postgres.New(db, ""), origin, send)
}
