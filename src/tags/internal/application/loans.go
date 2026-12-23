package application

import (
	"context"

	"github.com/w-brunette/ptag/src/tags/api"
	"github.com/w-brunette/ptag/src/tags/internal/domain"
)

func (m Manager) Move(ctx context.Context, actor, id string, v domain.Movement) error {
	if !api.ValidID(id) {
		return api.ErrUnavailable
	}
	v, err := v.Normalize()
	if err != nil {
		return api.ErrInvalid
	}
	err = m.repo.ApplyMovement(ctx, actor, id, v)
	switch err {
	case domain.ErrLoansDisabled:
		return api.ErrUnavailable
	case domain.ErrLoanConflict:
		return api.ErrConflict
	case domain.ErrMovement:
		return api.ErrInvalid
	}
	return err
}
