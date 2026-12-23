package admin

import "context"

func (s Service) RequestTrial(ctx context.Context, id string) error {
	return s.trials.RequestTrial(ctx, id)
}
func (s Service) PendingTrials(ctx context.Context, offset int) ([]TrialRequest, error) {
	return s.trials.PendingTrials(ctx, offset)
}
func (s Service) ApproveTrial(ctx context.Context, actor, id string) error {
	return s.trials.ApproveTrial(ctx, actor, id)
}
