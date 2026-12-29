package application

import (
	"context"
	"testing"
	"time"

	"github.com/w-brunette/ptag/src/tags/api"
	"github.com/w-brunette/ptag/src/tags/internal/domain"
	"github.com/w-brunette/ptag/src/tags/internal/repository"
)

type fieldRepo struct {
	repository.Owner
	active bool
	saved  domain.Revision
}

func (r *fieldRepo) Plan(context.Context, string) (repository.Plan, error) {
	return repository.Plan{Active: r.active}, nil
}
func (r *fieldRepo) Save(_ context.Context, _, _ string, e repository.Edit) error {
	r.saved = e.Profile
	return nil
}
func (r *fieldRepo) Find(context.Context, string) (domain.Tag, error) {
	return domain.Tag{Revision: 1, AccessUntil: time.Now().Add(time.Hour), ProtectionActive: r.active}, nil
}
func (r *fieldRepo) Revision(context.Context, string, int) (domain.Revision, error) {
	return r.saved, nil
}
func (r *fieldRepo) Record(context.Context, repository.Reading) (repository.Receipt, error) {
	return repository.Receipt{}, nil
}

func TestPublicFieldsByPlan(t *testing.T) {
	ctx := t.Context()
	repo := &fieldRepo{}
	manager := NewManager(repo, nil)
	edit := repository.Edit{Profile: domain.Revision{Description: "Ficha", Fields: []domain.Field{
		{Label: "Interno", Kind: "text", Value: "privado"},
		{Label: "Nome", Kind: "text", Value: "Lua", Public: true},
	}}}
	publish := func() error { return manager.Publish(ctx, "owner", "tag", edit) }
	if err := publish(); err != nil {
		t.Fatal(err)
	}
	edit.Profile.Fields = append(edit.Profile.Fields, domain.Field{Label: "Cidade", Kind: "text", Value: "São Paulo", Public: true})
	if err := publish(); err != api.ErrPublicFields || len(repo.saved.Fields) != 2 {
		t.Fatal(err, repo.saved)
	}
	repo.active = true
	if err := publish(); err != nil {
		t.Fatal(err)
	}
	reader := Reader{Repo: repo}
	for _, want := range []int{2, 1, 2} {
		repo.active = want == 2
		profile, err := reader.Read(ctx, "tag")
		if err != nil || len(profile.Fields) != want || profile.Fields[0].Value != "Lua" {
			t.Fatal(want, profile, err)
		}
	}
}
