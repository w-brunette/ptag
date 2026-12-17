package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/w-brunette/ptag/src/internal/tags/internal/application"
	"github.com/w-brunette/ptag/src/internal/tags/internal/domain"
	"gorm.io/gorm"
)

type Repository struct{ DB *gorm.DB }

func (r Repository) Find(ctx context.Context, id string) (domain.Tag, error) {
	var tag domain.Tag
	err := r.DB.WithContext(ctx).Table("tags").Select("id, paused, access_until, current_revision AS revision").Where("public_id = ?", id).Take(&tag).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return tag, application.ErrUnavailable
	}
	return tag, err
}

func (r Repository) Revision(ctx context.Context, id string, n int) (domain.Revision, error) {
	var row struct {
		Description, Fields string
		Photo               []byte
	}
	err := r.DB.WithContext(ctx).Table("tag_revisions").Select("description, photo, fields::text AS fields").Where("tag_id = ? AND number = ?", id, n).Take(&row).Error
	if err != nil {
		return domain.Revision{}, err
	}
	rev := domain.Revision{Description: row.Description, Photo: row.Photo}
	err = json.Unmarshal([]byte(row.Fields), &rev.Fields)
	return rev, err
}

func (r Repository) Record(ctx context.Context, v application.Reading) error {
	return r.DB.WithContext(ctx).Exec(`INSERT INTO tag_readings(tag_id,revision,reason,read_at)
 VALUES (?,NULLIF(?,0),NULLIF(?, ''),?)`, v.TagID, v.Revision, v.Reason, v.At).Error
}
