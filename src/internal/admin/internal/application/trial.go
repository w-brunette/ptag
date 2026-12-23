package application

import (
	"context"

	"github.com/w-brunette/ptag/src/internal/admin/api"
)

func (s Service) RequestTrial(ctx context.Context, id string) error {
	return s.trials.RequestTrial(ctx, id)
}
func (s Service) PendingTrials(ctx context.Context, offset int) ([]api.TrialRequest, error) {
	return s.trials.PendingTrials(ctx, offset)
}
func (s Service) ApproveTrial(ctx context.Context, actor, id string) error {
	return s.trials.ApproveTrial(ctx, actor, id)
}
