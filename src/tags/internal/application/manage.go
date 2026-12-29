package application

import (
	"context"
	"crypto/sha256"
	"encoding/hex"

	"github.com/w-brunette/ptag/src/tags/api"
	"github.com/w-brunette/ptag/src/tags/internal/domain"
	"github.com/w-brunette/ptag/src/tags/internal/repository"
)

type PhotoProcessor func(context.Context, []byte) ([]byte, []byte, error)
type Manager struct {
	repo         repository.Owner
	preparePhoto PhotoProcessor
}

func NewManager(repo repository.Owner, process PhotoProcessor) Manager {
	return Manager{repo: repo, preparePhoto: process}
}

func (m Manager) Snapshot(ctx context.Context, owner, id string, n int) (domain.Revision, error) {
	v, err := m.repo.Snapshot(ctx, owner, id, n)
	if err != nil {
		return domain.Revision{}, err
	}
	v.Fields = v.PublicFields()
	return v, nil
}

func (m Manager) Configure(ctx context.Context, owner, id string, o repository.Options) error {
	return m.repo.Configure(ctx, owner, id, o)
}

func (m Manager) Pause(ctx context.Context, owner, id string, paused bool) error {
	return m.repo.Pause(ctx, owner, id, paused)
}

func (m Manager) Inbox(ctx context.Context, owner string, offset, limit int) ([]repository.Message, error) {
	return m.repo.Inbox(ctx, owner, offset, limit)
}

func (m Manager) CurrentPhoto(ctx context.Context, owner, id string) ([]byte, error) {
	return m.repo.CurrentPhoto(ctx, owner, id)
}

func (m Manager) List(ctx context.Context, owner string) ([]repository.Item, error) {
	return m.repo.List(ctx, owner)
}

func (m Manager) Plan(ctx context.Context, owner string) (repository.Plan, error) {
	return m.repo.Plan(ctx, owner)
}

func (m Manager) Details(ctx context.Context, owner, id string) (repository.Details, error) {
	return m.repo.Details(ctx, owner, id)
}

func (m Manager) Activity(ctx context.Context, owner, id string) (repository.Activity, error) {
	return m.repo.Activity(ctx, owner, id)
}

func (m Manager) Ledger(ctx context.Context, owner, id string) (repository.Ledger, error) {
	return m.repo.Ledger(ctx, owner, id)
}

func (m Manager) Publish(ctx context.Context, owner, id string, edit repository.Edit) error {
	if err := edit.Profile.Validate(); err != nil {
		if err == domain.ErrPhoto {
			return api.ErrPhoto
		}
		return api.ErrInvalid
	}
	if len(edit.Profile.PublicFields()) > 1 {
		plan, err := m.repo.Plan(ctx, owner)
		if err != nil {
			return err
		}
		if !plan.Active {
			return api.ErrPublicFields
		}
	}
	if !edit.KeepPhoto && len(edit.Profile.Photo) > 0 {
		photo, thumb, err := m.preparePhoto(ctx, edit.Profile.Photo)
		if err != nil {
			return err
		}
		edit.Profile.Photo, edit.Thumbnail = photo, thumb
	}
	return m.repo.Save(ctx, owner, id, edit)
}

// IssueQR scopes retries of the same form to one tag in the authenticated account.
func (m Manager) IssueQR(ctx context.Context, owner, model, request string) (string, error) {
	if request == "" || len(request) > 64 || !domain.ValidModel(model) {
		return "", api.ErrInvalid
	}
	sum := sha256.Sum256([]byte(owner + ":" + model + ":" + request))
	return m.repo.CreateQR(ctx, owner, model, hex.EncodeToString(sum[:16]))
}

func (m Manager) Contact(ctx context.Context, publicID, reading, body string, lat, lon *float64) error {
	body, err := domain.Message(body, lat, lon)
	if err != nil {
		return api.ErrInvalid
	}
	if !api.ValidID(reading) || !api.ValidID(publicID) {
		return api.ErrUnavailable
	}
	return m.repo.SaveMessage(ctx, publicID, reading, body, lat, lon)
}
