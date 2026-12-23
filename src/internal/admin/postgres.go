package admin

import (
	"github.com/w-brunette/ptag/src/internal/admin/internal/infrastructure/postgres"
	"gorm.io/gorm"
)

func New(db *gorm.DB, adminEmail string) Service {
	repo := postgres.New(db, adminEmail)
	return Service{reports: repo, orders: repo, trials: repo, billing: repo}
}

// The operator command has a separate capability, unavailable to HTTP services.
func NewPlanOperator(db *gorm.DB) PlanOperator {
	return PlanOperator{plans: postgres.New(db, "")}
}
