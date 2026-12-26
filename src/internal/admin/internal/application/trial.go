package application

import (
	"context"

	"github.com/w-brunette/ptag/src/internal/admin/api"
)

func (s Service) ActivateTrial(ctx context.Context, id string) error {
	return s.trials.ActivateTrial(ctx, id)
}
func (s Service) ListTrials(ctx context.Context, offset int) ([]api.Trial, error) {
	return s.trials.ListTrials(ctx, offset)
}
