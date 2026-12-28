package postgres

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/w-brunette/ptag/src/tags/api"
	"github.com/w-brunette/ptag/src/tags/internal/domain"
	"gorm.io/gorm"
)

type Repository struct{ DB *gorm.DB }

func (r Repository) Find(ctx context.Context, id string) (domain.Tag, error) {
	var tag domain.Tag
	err := r.DB.WithContext(ctx).Table("tags AS t").
		Select(`t.id,t.loans_enabled,t.paused,t.access_until,t.current_revision AS revision,
 coalesce(c.personal_until>now(),false) AS protection_active`).
		Joins("LEFT JOIN customers c ON c.id=t.customer_id").
		Where("t.public_id = ?", id).Take(&tag).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return tag, api.ErrUnavailable
	}
	return tag, err
}

func (r Repository) Revision(ctx context.Context, id string, n int) (domain.Revision, error) {
	var row struct {
		Description, Fields string
		Photo               []byte
	}
	err := r.DB.WithContext(ctx).Table("tag_revisions AS v").Joins("LEFT JOIN tag_revisions s ON s.tag_id=v.tag_id AND s.number=v.photo_source").Select("v.description, coalesce(v.photo,s.photo) AS photo, v.fields::text AS fields").Where("v.tag_id = ? AND v.number = ?", id, n).Take(&row).Error
	if err != nil {
		return domain.Revision{}, err
	}
	rev := domain.Revision{Description: row.Description, Photo: row.Photo}
	err = json.Unmarshal([]byte(row.Fields), &rev.Fields)
	return rev, err
}
