package tags

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/w-brunette/ptag/src/tags/internal/application"
	"github.com/w-brunette/ptag/src/tags/internal/domain"
	"github.com/w-brunette/ptag/src/tags/internal/repository"
)

// The unimplemented repository methods panic if validation lets a write through.
type snapshotRepo struct{ repository.Owner }

func (snapshotRepo) Snapshot(context.Context, string, string, int) (domain.Revision, error) {
	return domain.Revision{Description: "Ficha", Fields: []domain.Field{
		{Label: "privado", Kind: "text", Value: "segredo"},
		{Label: "público", Kind: "text", Value: "visível", Public: true},
	}}, nil
}

func TestSnapshotFiltersBeforeLeavingModule(t *testing.T) {
	s := Service{manager: application.NewManager(snapshotRepo{}, preparePhoto)}
	r, err := s.Snapshot(t.Context(), "owner", "tag", 1)
	if err != nil || len(r.Fields) != 1 || r.Fields[0].Value != "visível" || !r.Fields[0].Public {
		t.Fatal(r, err)
	}
}

func TestRejectBeforeWrite(t *testing.T) {
	s := Service{manager: application.NewManager(snapshotRepo{}, preparePhoto)}
	ctx := t.Context()
	const id = "10000000-0000-0000-0000-000000000001"
	invalid := Edit{Profile: Revision{Description: "tag", Fields: []Field{{Label: "link", Kind: "url", Value: "inválido"}}}}
	if err := s.Publish(ctx, "owner", id, invalid); !errors.Is(err, ErrInvalid) {
		t.Fatal(err)
	}
	if err := s.Publish(ctx, "owner", id, Edit{Profile: Revision{Description: "tag", Photo: []byte("inválida")}}); !errors.Is(err, ErrPhoto) {
		t.Fatal(err)
	}
	if err := s.Move(ctx, "owner", id, Movement{Action: "retirar"}); !errors.Is(err, ErrInvalid) {
		t.Fatal(err)
	}
	if err := s.Contact(ctx, id, id, " ", nil, nil); !errors.Is(err, ErrInvalid) {
		t.Fatal(err)
	}
	if _, err := s.IssueQR(ctx, "owner", "inválido", "id"); !errors.Is(err, ErrInvalid) {
		t.Fatal(err)
	}
}

func TestServiceBoundary(t *testing.T) {
	service := reflect.TypeFor[Service]()
	for _, name := range []string{"Save", "ApplyMovement", "SaveMessage", "CreateQR"} {
		if _, ok := service.MethodByName(name); ok {
			t.Errorf("operação interna exposta: %s", name)
		}
	}
	for _, field := range reflect.VisibleFields(service) {
		if field.IsExported() {
			t.Errorf("dependência exposta: %s", field.Name)
		}
	}
	seen := map[reflect.Type]bool{}
	var check func(reflect.Type)
	check = func(v reflect.Type) {
		if seen[v] {
			return
		}
		seen[v] = true
		if strings.Contains(v.PkgPath(), "/internal/") || strings.HasPrefix(v.PkgPath(), "gorm.io/") {
			t.Errorf("tipo interno na API: %v", v)
		}
		switch v.Kind() {
		case reflect.Slice, reflect.Pointer, reflect.Array, reflect.Map:
			check(v.Elem())
		case reflect.Struct:
			for field := range v.Fields() {
				if field.IsExported() {
					check(field.Type)
				}
			}
		}
	}
	for i := 0; i < service.NumMethod(); i++ {
		m := service.Method(i).Type
		for j := 1; j < m.NumIn(); j++ {
			check(m.In(j))
		}
		for j := 0; j < m.NumOut(); j++ {
			check(m.Out(j))
		}
	}
}
