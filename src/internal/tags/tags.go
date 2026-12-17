// Package tags exposes the public use cases of the tags module.
package tags

import (
	"context"
	"regexp"

	"github.com/w-brunette/ptag/src/internal/tags/internal/application"
	"github.com/w-brunette/ptag/src/internal/tags/internal/domain"
	"github.com/w-brunette/ptag/src/internal/tags/internal/infrastructure/postgres"
	"gorm.io/gorm"
)

type Profile = application.Profile

var ErrUnavailable = application.ErrUnavailable
var publicID = regexp.MustCompile("(?i)^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$")

type Service struct {
	reader  application.Reader
	Manager application.Manager
}
type Edit = application.Edit
type Details = application.Details
type Item = application.Item

var ErrInvalid = domain.ErrInvalid
var ErrConflict = application.ErrConflict

func New(db *gorm.DB) Service {
	repo := postgres.Repository{DB: db}
	return Service{application.Reader{Repo: repo}, application.Manager{OwnerRepository: repo}}
}
func (s Service) Read(ctx context.Context, id string) (Profile, error) {
	if !publicID.MatchString(id) {
		return Profile{}, ErrUnavailable
	}
	return s.reader.Read(ctx, id)
}
