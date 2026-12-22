package admin

import "testing"

func TestCurrency(t *testing.T) {
	for input, want := range map[string]int64{"29,90": 2990, "29.9": 2990, "1": 100, "0,01": 1, "9999999,99": 999999999} {
		if n, err := cents(input); err != nil || n != want {
			t.Fatal(input, n, err)
		}
	}
	for _, bad := range []string{"-1", "0", "1,234", "1.000,00", "NaN", "10e2", "10000000", ""} {
		if _, err := cents(bad); err == nil {
			t.Fatal(bad)
		}
	}
	if BRL(123456789) != "R$ 1.234.567,89" {
		t.Fatal("valor inválido")
	}
}
