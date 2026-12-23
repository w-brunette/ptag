// Package tags exposes the public use cases of the tags module.
package tags

import (
	"context"

	"github.com/w-brunette/ptag/src/tags/internal/application"
	"github.com/w-brunette/ptag/src/tags/internal/domain"
	"github.com/w-brunette/ptag/src/tags/internal/infrastructure/postgres"
	"gorm.io/gorm"
)

type Profile = application.Profile

var ErrUnavailable = application.ErrUnavailable

type Service struct {
	reader  application.Reader
	Manager application.Manager
}
type Edit = application.Edit
type Details = application.Details
type Options = application.Options
type Plan = application.Plan

const MonthlyReadings = application.MonthlyReadings

type Activity = application.Activity
type Item = application.Item
type Ledger = application.Ledger
type Movement = application.Movement

func ValidID(id string) bool { return application.UUID.MatchString(id) }

var ErrInvalid = domain.ErrInvalid
var ErrConflict = application.ErrConflict

func New(db *gorm.DB) Service {
	repo := postgres.Repository{DB: db}
	return Service{application.Reader{Repo: repo}, application.Manager{OwnerRepository: repo}}
}
func (s Service) Read(ctx context.Context, id string) (Profile, error) {
	if !application.UUID.MatchString(id) {
		return Profile{}, ErrUnavailable
	}
	return s.reader.Read(ctx, id)
}
