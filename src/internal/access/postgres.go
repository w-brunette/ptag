package access

import (
	"github.com/w-brunette/ptag/src/internal/access/internal/infrastructure/postgres"
	"gorm.io/gorm"
)

func New(db *gorm.DB, adminEmail string, deliver Delivery) Service {
	repo := postgres.New(db, adminEmail)
	return Service{adminEmail: adminEmail, deliver: deliver, links: repo, sessions: repo}
}

func NewAlerts(db *gorm.DB, origin string, send SendMail) Alerts {
	return Alerts{notices: postgres.New(db, ""), Origin: origin, Send: send}
}
