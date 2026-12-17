package application

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"github.com/w-brunette/ptag/src/internal/tags/internal/domain"
	"time"
)

var ErrConflict = errors.New("O perfil mudou. Reabra o cadastro para conferir a versão mais recente.")

type Item struct {
	PublicID, Model, Description string
	Revision                     int
	Paused                       bool
}
type Event struct {
	At       time.Time
	Revision int
	Reason   string
}
type Details struct {
	Item
	Current domain.Revision
	History []Event
}
type Edit struct {
	Base      int
	Profile   domain.Revision
	KeepPhoto bool
}
type OwnerRepository interface {
	CreateQR(context.Context, string, string, string) (string, error)
	List(context.Context, string) ([]Item, error)
	Details(context.Context, string, string) (Details, error)
	Save(context.Context, string, string, Edit) error
	Pause(context.Context, string, string, bool) error
	Snapshot(context.Context, string, string, int) (domain.Revision, error)
}
type Manager struct{ OwnerRepository }

func (m Manager) Publish(ctx context.Context, owner, id string, edit Edit) error {
	if err := edit.Profile.Validate(); err != nil {
		return err
	}
	return m.Save(ctx, owner, id, edit)
}

// IssueQR scopes retries of the same form to one tag in the authenticated account.
func (m Manager) IssueQR(ctx context.Context, owner, model, request string) (string, error) {
	if request == "" || len(request) > 64 || (model != "pet" && model != "produto" && model != "outro") {
		return "", domain.ErrInvalid
	}
	sum := sha256.Sum256([]byte(owner + ":" + model + ":" + request))
	return m.CreateQR(ctx, owner, model, hex.EncodeToString(sum[:16]))
}
