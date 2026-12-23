package admin

import (
	"testing"

	"github.com/w-brunette/ptag/src/internal/admin/api"
)

func TestBRL(t *testing.T) {
	if api.BRL(123456789) != "R$ 1.234.567,89" {
		t.Fatal("valor inválido")
	}
}
