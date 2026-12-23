package application

import "context"

func (s Service) StartImpersonation(ctx context.Context, session, target string) error {
	return s.sessions.StartImpersonation(ctx, digest(session), target)
}

func (s Service) EndImpersonation(ctx context.Context, session, target string) error {
	return s.sessions.EndImpersonation(ctx, digest(session), target)
}
