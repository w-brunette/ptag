package domain

import (
	"testing"
	"time"
)

func TestAvailability(t *testing.T) {
	now := time.Now()
	tag := Tag{Revision: 1, AccessUntil: now}
	if tag.UnavailableAt(now) != "expired" {
		t.Fatal("prazo encerrado")
	}
	tag.AccessUntil = now.Add(time.Hour)
	if tag.UnavailableAt(now) != "" {
		t.Fatal("perfil publicado")
	}
	tag.Paused = true
	if tag.UnavailableAt(now) != "paused" {
		t.Fatal("pausa voluntária")
	}
}

func TestVisibilityIsOptIn(t *testing.T) {
	r := Revision{Fields: []Field{{Label: "endereço"}, {Label: "nome", Public: true}}}
	fields := r.PublicFields()
	if len(fields) != 1 || fields[0].Label != "nome" {
		t.Fatal(fields)
	}
}
