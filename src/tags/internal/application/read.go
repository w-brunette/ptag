package application

import (
	"context"
	"time"

	"github.com/w-brunette/ptag/src/tags/api"
	"github.com/w-brunette/ptag/src/tags/internal/repository"
)

type Profile struct {
	LoansEnabled bool
	repository.Receipt
	PublicID    string
	Photo       []byte
	Description string
	Fields      []Field
}
type Field struct{ Label, Kind, Value string }

type Reader struct{ Repo repository.Readings }

func (r Reader) Read(ctx context.Context, publicID string) (Profile, error) {
	tag, err := r.Repo.Find(ctx, publicID)
	if err != nil {
		return Profile{}, err
	}
	reading := repository.Reading{TagID: tag.ID, At: time.Now().UTC()}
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
			if !tag.ProtectionActive {
				break
			}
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
		return Profile{}, api.ErrUnavailable
	}
	return profile, nil
}
