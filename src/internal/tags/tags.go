// Package tags exposes the public use cases of the tags module.
package tags

import (
	"context"
	"regexp"

	"github.com/w-brunette/ptag/src/internal/tags/internal/application"
	"github.com/w-brunette/ptag/src/internal/tags/internal/infrastructure/postgres"
	"gorm.io/gorm"
)

type Profile = application.Profile

var ErrUnavailable = application.ErrUnavailable
var publicID = regexp.MustCompile("(?i)^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$")

type Service struct{ reader application.Reader }

func New(db *gorm.DB) Service {
	return Service{application.Reader{Repo: postgres.Repository{DB: db}}}
}
func (s Service) Read(ctx context.Context, id string) (Profile, error) {
	if !publicID.MatchString(id) {
		return Profile{}, ErrUnavailable
	}
	return s.reader.Read(ctx, id)
}
