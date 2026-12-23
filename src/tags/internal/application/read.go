package application

import (
	"context"
	"time"

	"github.com/w-brunette/ptag/src/tags/api"
	"github.com/w-brunette/ptag/src/tags/internal/domain"
)

var ErrUnavailable = api.ErrUnavailable

type Repository interface {
	Find(context.Context, string) (domain.Tag, error)
	Revision(context.Context, string, int) (domain.Revision, error)
	Record(context.Context, Reading) (Receipt, error)
}

type Reading struct {
	TagID    string
	Revision int
	Reason   string
	At       time.Time
}

type Receipt struct {
	Lost      bool
	ReadingID string
}

type Profile struct {
	LoansEnabled bool
	Receipt
	PublicID    string
	Photo       []byte
	Description string
	Fields      []Field
}
type Field struct{ Label, Kind, Value string }

type Reader struct{ Repo Repository }

func (r Reader) Read(ctx context.Context, publicID string) (Profile, error) {
	tag, err := r.Repo.Find(ctx, publicID)
	if err != nil {
		return Profile{}, err
	}
	reading := Reading{TagID: tag.ID, At: time.Now().UTC()}
	reading.Reason = tag.UnavailableAt(reading.At)
	var profile Profile
	if reading.Reason == "" {
		reading.Revision = tag.Revision
		rev, err := r.Repo.Revision(ctx, tag.ID, reading.Revision)
		if err != nil {
			return Profile{}, err
		}
		profile.Description = rev.Description
		profile.Photo = rev.Photo
		for _, f := range rev.PublicFields() {
			profile.Fields = append(profile.Fields, Field{f.Label, f.Kind, f.Value})
		}
	}
	profile.PublicID = publicID
	if tag.ProtectionActive {
		profile.LoansEnabled = tag.LoansEnabled
		profile.Receipt, err = r.Repo.Record(ctx, reading)
		if err != nil {
			return Profile{}, err
		}
	}
	if reading.Reason != "" {
		return Profile{}, ErrUnavailable
	}
	return profile, nil
}
