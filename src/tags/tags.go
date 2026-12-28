// Package tags exposes the public use cases of the tags module.
package tags

import (
	"context"

	"github.com/w-brunette/ptag/src/tags/api"
	"github.com/w-brunette/ptag/src/tags/internal/application"
	"github.com/w-brunette/ptag/src/tags/internal/domain"
	"github.com/w-brunette/ptag/src/tags/internal/repository"
)

var (
	ErrUnavailable = api.ErrUnavailable
	ErrInvalid     = api.ErrInvalid
	ErrPhoto       = api.ErrPhoto
	ErrConflict    = api.ErrConflict
)

const MonthlyReadings = api.MonthlyReadings

type Service struct {
	reader  application.Reader
	manager application.Manager
}

func ValidID(id string) bool { return api.ValidID(id) }

func ValidModel(model string) bool { return domain.ValidModel(model) }

func (s Service) Read(ctx context.Context, id string) (Profile, error) {
	if !ValidID(id) {
		return Profile{}, ErrUnavailable
	}
	p, err := s.reader.Read(ctx, id)
	if err != nil {
		return Profile{}, err
	}
	return Profile{
		PublicID: p.PublicID, LoansEnabled: p.LoansEnabled, Lost: p.Lost, ReadingID: p.ReadingID,
		Photo: p.Photo, Description: p.Description,
		Fields: convert(p.Fields, func(f application.Field) PublicField { return PublicField(f) }),
	}, nil
}

func (s Service) Publish(ctx context.Context, owner, id string, edit Edit) error {
	rev := domain.Revision{Photo: edit.Profile.Photo, Description: edit.Profile.Description,
		Fields: convert(edit.Profile.Fields, func(f Field) domain.Field { return domain.Field(f) })}
	return s.manager.Publish(ctx, owner, id, repository.Edit{Base: edit.Base, KeepPhoto: edit.KeepPhoto, Profile: rev})
}

func (s Service) IssueQR(ctx context.Context, owner, model, request string) (string, error) {
	return s.manager.IssueQR(ctx, owner, model, request)
}

func (s Service) Move(ctx context.Context, owner, id string, v Movement) error {
	return s.manager.Move(ctx, owner, id, domain.Movement(v))
}

func (s Service) Contact(ctx context.Context, id, reading, body string, lat, lon *float64) error {
	return s.manager.Contact(ctx, id, reading, body, lat, lon)
}

func (s Service) Configure(ctx context.Context, owner, id string, o Options) error {
	return s.manager.Configure(ctx, owner, id, repository.Options(o))
}

func (s Service) Pause(ctx context.Context, owner, id string, paused bool) error {
	return s.manager.Pause(ctx, owner, id, paused)
}

func (s Service) Inbox(ctx context.Context, owner string, offset, limit int) ([]Message, error) {
	messages, err := s.manager.Inbox(ctx, owner, offset, limit)
	return convert(messages, func(m repository.Message) Message { return Message(m) }), err
}

func (s Service) CurrentPhoto(ctx context.Context, owner, id string) ([]byte, error) {
	return s.manager.CurrentPhoto(ctx, owner, id)
}

func (s Service) List(ctx context.Context, owner string) ([]Item, error) {
	items, err := s.manager.List(ctx, owner)
	return convert(items, func(i repository.Item) Item { return Item(i) }), err
}

func (s Service) Plan(ctx context.Context, owner string) (Plan, error) {
	p, err := s.manager.Plan(ctx, owner)
	return Plan(p), err
}

func (s Service) Ledger(ctx context.Context, owner, id string) (Ledger, error) {
	v, err := s.manager.Ledger(ctx, owner, id)
	if err != nil {
		return Ledger{}, err
	}
	return Ledger{PublicID: v.PublicID, Description: v.Description, Enabled: v.Enabled, Available: v.Available, LastID: v.LastID,
		Current: (*Loan)(v.Current), History: convert(v.History, func(l repository.Loan) Loan { return Loan(l) })}, nil
}

func (s Service) Activity(ctx context.Context, owner, id string) (Activity, error) {
	v, err := s.manager.Activity(ctx, owner, id)
	if err != nil {
		return Activity{}, err
	}
	return Activity{Reads: v.Reads, Checkouts: v.Checkouts, Returns: v.Returns,
		Recent:  convert(v.Recent, func(e repository.ActivityEvent) ActivityEvent { return ActivityEvent(e) }),
		Regions: convert(v.Regions, func(r repository.Region) Region { return Region(r) })}, nil
}

func (s Service) Details(ctx context.Context, owner, id string) (Details, error) {
	v, err := s.manager.Details(ctx, owner, id)
	if err != nil {
		return Details{}, err
	}
	return Details{Options: Options(v.Options), Plan: Plan(v.Plan), Quota: Quota(v.Quota), Item: Item(v.Item),
		Publications: convert(v.Publications, func(p repository.Publication) api.Publication { return api.Publication(p) }),
		Current:      revision(v.Current), Messages: convert(v.Messages, func(m repository.Message) Message { return Message(m) }),
		History: convert(v.History, func(e repository.Event) Event { return Event(e) })}, nil
}

// Snapshot returns only the fields that were public in this revision.
func (s Service) Snapshot(ctx context.Context, owner, id string, n int) (Revision, error) {
	v, err := s.manager.Snapshot(ctx, owner, id, n)
	if err != nil {
		return Revision{}, err
	}
	return revision(v), nil
}

func revision(v domain.Revision) Revision {
	return Revision{Photo: v.Photo, Description: v.Description, Fields: convert(v.Fields, func(f domain.Field) Field { return Field(f) })}
}

func convert[A, B any](in []A, f func(A) B) []B {
	if in == nil {
		return nil
	}
	out := make([]B, len(in))
	for i, v := range in {
		out[i] = f(v)
	}
	return out
}
